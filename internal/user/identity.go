package user

import (
	"context"
	"errors"
	"strings"

	"github.com/JuD4Mo/gopher-gains/internal/auth"
	"github.com/JuD4Mo/gopher-gains/internal/errs"
	"github.com/JuD4Mo/gopher-gains/internal/keycloak"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rs/zerolog"
)

const maxNameLength = 50

// ResolveUser returns the local id of the person in the token. The first time it
// links an existing user with the same verified email, or creates a new one.
func (s *service) ResolveUser(ctx context.Context, claims auth.Claims) (int, error) {
	user, err := s.repo.GetByKeycloakId(ctx, claims.Subject)
	if err == nil {
		s.syncProfile(ctx, user, claims)
		return user.Id, nil
	}
	if !errors.Is(err, errs.ErrNotFound) {
		return 0, err
	}

	// Without this, anyone could register with someone else's email and take their data.
	if !claims.EmailVerified || claims.Email == "" {
		return 0, errs.NewForbiddenError("verify your email to continue", true)
	}

	user, err = s.repo.LinkByEmail(ctx, claims.Email, claims.Subject)
	if err == nil {
		return user.Id, nil
	}
	if !errors.Is(err, errs.ErrNotFound) {
		return 0, err
	}

	name, lastName := profileNames(claims)
	user, err = s.repo.CreateFromToken(ctx, name, lastName, claims.Email, claims.Subject)
	if err != nil {
		// Another request of this same person may have created it a moment ago.
		if isUniqueViolation(err) {
			if user, again := s.repo.GetByKeycloakId(ctx, claims.Subject); again == nil {
				return user.Id, nil
			}
			return 0, errs.NewForbiddenError("this email already belongs to another account, ask an administrator", true)
		}
		return 0, err
	}
	return user.Id, nil
}

func (s *service) GetMe(ctx context.Context) (*Me, error) {
	p := auth.From(ctx)
	user, err := s.GetUserById(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	role := "user"
	if p.Admin {
		role = "admin"
	}
	return &Me{User: *user, Role: role}, nil
}

func (s *service) UpdateMe(ctx context.Context, updateMeDto *UpdateMeDto) (*Me, error) {
	_, err := s.UpdateUser(ctx, auth.From(ctx).UserID, &UpdateUserDto{
		Name:     &updateMeDto.Name,
		LastName: &updateMeDto.LastName,
	})
	if err != nil {
		return nil, err
	}
	return s.GetMe(ctx)
}

// syncProfile copies changes made in Keycloak. A token older than the last local
// change is ignored, so it cannot undo an edit made by an administrator.
func (s *service) syncProfile(ctx context.Context, user *User, claims auth.Claims) {
	if !claims.IssuedAt.After(user.UpdatedAt) {
		return
	}
	var change UpdateUserDto
	name, lastName := profileNames(claims)
	if claims.GivenName != "" && name != user.Name {
		change.Name = &name
	}
	if claims.FamilyName != "" && lastName != user.LastName {
		change.LastName = &lastName
	}
	if claims.EmailVerified && claims.Email != "" && claims.Email != user.Email {
		change.Email = &claims.Email
	}
	if change == (UpdateUserDto{}) {
		return
	}
	if _, err := s.repo.Update(ctx, user.Id, &change); err != nil {
		zerolog.Ctx(ctx).Warn().Err(err).Int("user_id", user.Id).Msg("could not copy the profile from keycloak")
	}
}

func profileNames(claims auth.Claims) (string, string) {
	name := claims.GivenName
	if name == "" {
		name, _, _ = strings.Cut(claims.Email, "@")
	}
	return cut(name), cut(claims.FamilyName)
}

func cut(text string) string {
	runes := []rune(text)
	if len(runes) > maxNameLength {
		runes = runes[:maxNameLength]
	}
	return string(runes)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func translateAccountError(err error) error {
	switch {
	case errors.Is(err, keycloak.ErrConflict):
		return errs.NewBadRequestError("Validation failed", true, nil, []errs.FieldError{{Field: "email", Error: "is already in use"}})
	case errors.Is(err, keycloak.ErrRejected):
		return errs.NewBadRequestError("the account data was rejected: "+strings.TrimPrefix(err.Error(), keycloak.ErrRejected.Error()+": "), true, nil, nil)
	}
	return err
}
