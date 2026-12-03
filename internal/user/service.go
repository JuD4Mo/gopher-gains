package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/JuD4Mo/gopher-gains/internal/errs"
	"github.com/JuD4Mo/gopher-gains/internal/keycloak"
	"github.com/rs/zerolog"
)

type service struct {
	repo     Repository
	accounts Accounts
}

func NewService(repo Repository, accounts Accounts) Service {
	return &service{
		repo:     repo,
		accounts: accounts,
	}
}

func (s *service) CreateUser(ctx context.Context, createUserDto *CreateUserDto) (*User, error) {
	keycloakId, err := s.accounts.CreateUser(ctx, keycloak.Profile{
		Email:     createUserDto.Email,
		FirstName: createUserDto.Name,
		LastName:  createUserDto.LastName,
	}, createUserDto.Password)
	if err != nil {
		return nil, translateAccountError(err)
	}

	user, err := s.repo.Create(ctx, createUserDto, keycloakId)
	if err != nil {
		// Do not leave an account without its user, even if the request was cancelled.
		cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 8*time.Second)
		defer cancel()
		if cleanErr := s.accounts.DeleteUser(cleanCtx, keycloakId); cleanErr != nil {
			zerolog.Ctx(ctx).Error().Err(cleanErr).Str("keycloak_id", keycloakId).Msg("could not remove the orphan account")
		}
		return nil, err
	}

	return user, nil
}

func (s *service) GetAllUsers(ctx context.Context, filters Filters, limit, offset int) ([]User, error) {
	users, err := s.repo.GetAll(ctx, filters, limit, offset)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (s *service) GetUserById(ctx context.Context, id int) (*User, error) {
	user, err := s.repo.GetById(ctx, id)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, errs.NewNotFoundError(
				fmt.Sprintf("error! user with id: %d not found", id),
				true,
				nil,
			)
		}
		return nil, err
	}

	return user, nil
}

func (s *service) UpdateUser(ctx context.Context, id int, updateUserDto *UpdateUserDto) (*User, error) {
	current, err := s.GetUserById(ctx, id)
	if err != nil {
		return nil, err
	}

	if current.KeycloakId == nil && updateUserDto.Password != nil {
		return nil, errs.NewBadRequestError("this user has not signed in yet and has no account", true, nil, nil)
	}

	if current.KeycloakId != nil {
		profile := keycloak.Profile{Email: current.Email, FirstName: current.Name, LastName: current.LastName}
		if updateUserDto.Email != nil {
			profile.Email = *updateUserDto.Email
		}
		if updateUserDto.Name != nil {
			profile.FirstName = *updateUserDto.Name
		}
		if updateUserDto.LastName != nil {
			profile.LastName = *updateUserDto.LastName
		}
		if updateUserDto.Name != nil || updateUserDto.LastName != nil || updateUserDto.Email != nil {
			if err := s.accounts.UpdateUser(ctx, *current.KeycloakId, profile); err != nil {
				return nil, translateAccountError(err)
			}
		}
		if updateUserDto.Password != nil {
			if err := s.accounts.SetPassword(ctx, *current.KeycloakId, *updateUserDto.Password); err != nil {
				return nil, translateAccountError(err)
			}
		}
	}

	user, err := s.repo.Update(ctx, id, updateUserDto)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *service) Count(ctx context.Context, filters Filters) (int, error) {
	numUsers, err := s.repo.Count(ctx, filters)
	if err != nil {
		return 0, err
	}

	return numUsers, nil
}
