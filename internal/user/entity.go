package user

import "time"

type (
	User struct {
		Id         int       `json:"id" db:"id"`
		Name       string    `json:"name" db:"name"`
		LastName   string    `json:"lastName" db:"last_name"`
		Email      string    `json:"email" db:"email"`
		KeycloakId *string   `json:"-" db:"keycloak_id"`
		CreatedAt  time.Time `json:"createdAt" db:"created_at"`
		UpdatedAt  time.Time `json:"updatedAt" db:"updated_at"`
	}

	// Me is the signed in user.
	Me struct {
		User
		Role string `json:"role"`
	}

	Filters struct {
		Name     string
		LastName string
		Email    string
		Order    int
	}
)
