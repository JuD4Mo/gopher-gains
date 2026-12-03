package user

import (
	"context"

	"github.com/JuD4Mo/gopher-gains/internal/auth"
	"github.com/JuD4Mo/gopher-gains/internal/keycloak"
)

type Repository interface {
	Create(ctx context.Context, createUserDto *CreateUserDto, keycloakId string) (*User, error)
	GetByKeycloakId(ctx context.Context, keycloakId string) (*User, error)
	LinkByEmail(ctx context.Context, email, keycloakId string) (*User, error)
	CreateFromToken(ctx context.Context, name, lastName, email, keycloakId string) (*User, error)
	GetAll(ctx context.Context, filters Filters, limit, offset int) ([]User, error)
	GetById(ctx context.Context, id int) (*User, error)
	Update(ctx context.Context, id int, updateUserDto *UpdateUserDto) (*User, error)
	Count(ctx context.Context, filters Filters) (int, error)
}

// Accounts is where sign in data lives (Keycloak).
type Accounts interface {
	CreateUser(ctx context.Context, p keycloak.Profile, password string) (string, error)
	UpdateUser(ctx context.Context, id string, p keycloak.Profile) error
	SetPassword(ctx context.Context, id, password string) error
	DeleteUser(ctx context.Context, id string) error
}

type Service interface {
	auth.Resolver
	GetMe(ctx context.Context) (*Me, error)
	UpdateMe(ctx context.Context, updateMeDto *UpdateMeDto) (*Me, error)
	CreateUser(ctx context.Context, createUserDto *CreateUserDto) (*User, error)
	GetAllUsers(ctx context.Context, filters Filters, limit, offset int) ([]User, error)
	GetUserById(ctx context.Context, id int) (*User, error)
	UpdateUser(ctx context.Context, id int, updateUserDto *UpdateUserDto) (*User, error)
	Count(ctx context.Context, filters Filters) (int, error)
}
