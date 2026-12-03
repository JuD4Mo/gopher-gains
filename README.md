# gopher-gains

A lightweight Go API for tracking weight and rep progress across gym sessions. No bloat, no social features, just the numbers.

Built as a hands-on project to practice Go backend development after building CLI tools.

## Requirements

- Go 1.25+
- PostgreSQL 16
- Keycloak 26 with the `gopher-gains` realm

## Setup

1. Copy `.env.template` to `.env` and fill in the database and Keycloak values
2. Run the project

## Run

```bash
go mod tidy
go run ./cmd/api
```

## Sign in

Every `/api/v1` request needs a Keycloak access token: `Authorization: Bearer <token>`. The API checks its signature, issuer, audience (`gopher-gains-api`) and expiry. Passwords live only in Keycloak.

The first request of a person links the existing user with the same verified email, or creates one. `GET /users/me` returns it.

| | Member | Admin (realm role `admin`) |
|---|---|---|
| Exercises | read | read and edit |
| Routines | default, own and assigned; edits own | all |
| Sessions, sets, 1RM, progress | own | all |
| Assign routines | to themselves | to anyone |
| Users | only `/users/me` | all |

Members get their own data whatever `userId` they send. Someone else's records answer 404.
