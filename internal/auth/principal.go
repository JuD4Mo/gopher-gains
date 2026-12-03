// Package auth checks Keycloak tokens and tells the rest of the API who is calling.
package auth

import (
	"context"

	"github.com/JuD4Mo/gopher-gains/internal/errs"
)

// Principal is the person making the request.
type Principal struct {
	UserID int
	Admin  bool
}

type contextKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, contextKey{}, p)
}

// From returns the caller. Without one it returns a Principal that can access nothing.
func From(ctx context.Context) Principal {
	p, _ := ctx.Value(contextKey{}).(Principal)
	return p
}

// CanAccess tells if the caller may see or change something owned by ownerID.
func (p Principal) CanAccess(ownerID int) bool {
	return p.Admin || (p.UserID > 0 && p.UserID == ownerID)
}

// ScopeUser is the user a list must be limited to. Admins get what they asked
// for (0 means everyone); anyone else only gets their own records.
func (p Principal) ScopeUser(requested int) int {
	if p.Admin {
		return requested
	}
	if p.UserID <= 0 {
		return -1 // matches nobody
	}
	return p.UserID
}

// TargetUser is the user an action is for. Only admins may act for someone else.
func (p Principal) TargetUser(requested int) int {
	if p.Admin && requested > 0 {
		return requested
	}
	return p.UserID
}

func ErrForbidden() error {
	return errs.NewForbiddenError("you are not allowed to do this", true)
}
