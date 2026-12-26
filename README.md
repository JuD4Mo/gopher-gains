# Gopher Gains API

REST API for recording strength training: exercises, routines, workout sessions and the sets performed in each one. It is written in Go, stores its data in PostgreSQL and delegates authentication to Keycloak.

The web client is in [gopher-gains-front](https://github.com/JuD4Mo/gopher-gains-front).

## Contents

- [Features](#features)
- [Technology](#technology)
- [Architecture](#architecture)
- [Getting started](#getting-started)
- [Configuration](#configuration)
- [Authentication](#authentication)
- [Authorization](#authorization)
- [API reference](#api-reference)
- [Database](#database)
- [Development](#development)
- [Known limitations](#known-limitations)

## Features

- Exercise catalog organized by muscle group, in English and Spanish (names and descriptions; execution tips are English only for now).
- Exercises of your own: a member can add one the catalog lacks. Only its owner sees it.
- Unilateral exercises: their sets are logged per side (left and right). A member can mark a catalog exercise as unilateral for themselves only.
- Timed exercises, such as a plank: their sets are logged in seconds. A member can choose it for a catalog exercise, for themselves only.
- Default routines, managed by administrators, and custom routines owned by each user.
- Ordered exercises within a routine, and assignment of routines to users.
- Workout sessions with weight, repetitions, RIR (repetitions in reserve) or RPE, and failure per set. Each set keeps the scale it was written in; the value is stored as RIR (RPE = 10 - RIR).
- Warm-up sets, kept but left out of the 1RM and of progress. Weights in kilos or pounds: `weight` is always kilos and `weightUnit` says how it was written.
- Estimated one-repetition maximum: the Epley and Brzycki formulas averaged on the best set (1 to 12 repetitions) of the four weeks before the exercise was last trained.
- Progress of a set compared with the previous session.
- Offline sync: a device sends the sessions and sets it changed without internet, and asks for what changed elsewhere. The newer change wins.
- Access control by role and by ownership.

## Technology

| Purpose | Tool |
|---|---|
| Language | Go 1.25 |
| Router | chi v5 |
| Database | PostgreSQL 16, pgx v5 |
| Migrations | tern v2, embedded in the binary |
| Authentication | Keycloak 26, go-oidc v3 |
| Configuration | koanf, environment variables |
| Validation | go-playground/validator v10 |
| Logging | zerolog |
| Live reload | Air |

## Architecture

Each domain package separates HTTP, business rules and data access:

```
request -> middleware -> controller -> service -> repository -> PostgreSQL
                                          |
                                          +-> Keycloak admin API (users only)
```

```
cmd/api/               entry point
internal/
  auth/                token verification, roles and the current user
  config/              environment variables
  database/            connection pool and migrations
  errs/                HTTP and domain errors
  exercise/            exercise catalog and one-repetition maximum
  keycloak/            client for the Keycloak admin API
  middleware/          recovery, request logging and CORS
  response/            JSON responses
  router/              routes
  routine/             routines, their exercises and their assignments
  server/              HTTP server
  user/                users and their link to Keycloak
  workoutsession/      sessions, sets and progress
pkg/
  logger/  meta/  sqlerr/  validation/
```

## Getting started

### Requirements

- Go 1.25 or later
- PostgreSQL 16
- Keycloak 26, with the realm described in [Authentication](#authentication)

### Installation

```bash
git clone https://github.com/JuD4Mo/gopher-gains.git
cd gopher-gains
cp .env.template .env
```

Fill in `.env`. The included Compose file starts PostgreSQL only, with user `postgres`, password `postgres` and database `gopher-gains-db`:

```bash
docker compose up -d
```

Run the API:

```bash
go run ./cmd/api
```

Pending migrations are applied at startup. To check that the server is up:

```bash
curl http://localhost:8080/health
```

## Configuration

All variables are read from the environment or from `.env`.

| Variable | Description |
|---|---|
| `APP_PRIMARY.ENV` | Environment name, such as `local` |
| `APP_SERVER.PORT` | HTTP port |
| `APP_SERVER.READ_TIMEOUT`, `WRITE_TIMEOUT`, `IDLE_TIMEOUT` | Server timeouts, in seconds |
| `APP_SERVER.CORS_ALLOWED_ORIGINS` | Address of the web client. Use `http://localhost:4200` for local development |
| `APP_DATABASE.HOST`, `PORT`, `USER`, `PASSWORD`, `NAME`, `SSL_MODE` | Database connection |
| `APP_DATABASE.MAX_OPEN_CONNS`, `MAX_IDLE_CONNS`, `CONN_MAX_LIFETIME`, `CONN_MAX_IDLE_TIME` | Connection pool |
| `APP_PAGINATION.PAGINATOR_LIMIT_DEFAULT` | Page size when `limit` is not sent |
| `APP_AUTH.ISSUER` | Realm address as the browser sees it. It must match the `iss` claim |
| `APP_AUTH.JWKS_URL` | Public keys used to verify signatures |
| `APP_AUTH.AUDIENCE` | Expected audience: `gopher-gains-api` |
| `APP_AUTH.TOKEN_URL` | Token endpoint for the service account |
| `APP_AUTH.ADMIN_URL` | Keycloak admin API of the realm |
| `APP_AUTH.CLIENT_ID`, `CLIENT_SECRET` | Credentials of the service account |

Do not commit `.env`.

## Authentication

Every request under `/api/v1` requires a Keycloak access token:

```
Authorization: Bearer <token>
```

The API verifies its signature, issuer, audience and expiration. Passwords are stored only in Keycloak.

The first request of a person links the existing user with the same verified email, or creates one.

### Realm requirements

| Element | Configuration |
|---|---|
| Realm | `gopher-gains`, with email as username and email verification |
| Realm role | `admin` |
| Client `gopher-gains-web` | Public, standard flow with PKCE (S256), and an audience mapper that adds `gopher-gains-api` to the access token |
| Client `gopher-gains-api` | Confidential, with a service account that has `manage-users` and `view-users` from `realm-management` |

## Authorization

| Resource | Member | Administrator |
|---|---|---|
| Exercises | Read | Read, create and edit |
| Routines | Read default, own and assigned; edit own | All |
| Sessions, sets, one-repetition maximum, progress | Own | All |
| Routine assignments | To themselves | To anyone |
| Users | Own profile, through `/users/me` | All |

Members receive their own data regardless of the `userId` they send. Records that belong to someone else answer `404`.

## API reference

Base path: `/api/v1`. Routes marked with **A** require the `admin` role.

### Exercises

| Method | Path | |
|---|---|---|
| `POST` | `/exercise/create` | An admin adds to the catalog; a member makes one only they see. `409` if they already see one with that name (any language, case and accents ignored) |
| `GET` | `/exercise/getAll` | Filters: `name` (every word, in English or Spanish, accents ignored), `muscleGroup`, `mine=true` (only your own). `order`: `0` newest first, `1` oldest first, `2` by name |
| `GET` | `/exercise/getById/{id}` | |
| `GET` | `/exercise/onerm/{exerciseId}` | Estimated one-repetition maximum and the set it comes from. Optional: `userId`, `side` (`left` or `right`; all sets when left out) |
| `PATCH` | `/exercise/update/{id}` | Admins change any exercise; members their own |
| `PUT` | `/exercise/unilateral/{id}` | Body `{"unilateral": bool}`. On a catalog exercise it saves the caller's own choice, for them only; on their own exercise it changes the exercise |
| `DELETE` | `/exercise/unilateral/{id}` | Drops the caller's own choice for a catalog exercise: back to the catalog's value |
| `PUT` | `/exercise/timed/{id}` | Body `{"timed": bool}`: log the exercise in seconds. Same rules as `unilateral` |
| `PUT` | `/exercise/muscle/{id}` | Body `{"muscle": "quads"}`: the muscle the exercise counts for. Same rules as `unilateral` |

Exercises come in the language of `Accept-Language` (`es` or English). A translated one also carries `originalName`, its English name. The catalog is stored in English; the Spanish lives in `exercise_translation`, keyed by the English name, so it finds the catalog wherever it was loaded from.

Every exercise carries `unilateral`: whether its sets are logged per side, as the caller sees it (their own choice for a catalog exercise if they made one, else the catalog's). Migration 010 marks the catalog by its English names; a database whose catalog is loaded later needs the same update run again:

```sql
UPDATE exercise SET unilateral = TRUE
WHERE owner_id IS NULL
  AND name ~* '\m(one|single)[- ](arm|leg|hand)\M|unilateral|\mpistol\M';
```

`timed` works the same way: whether the caller logs the exercise in seconds. Migration 012 marks the catalog's holds, with an update to run again too:

```sql
UPDATE exercise SET timed = TRUE
WHERE owner_id IS NULL
  AND lower(name) IN ('back lever', 'bodyweight incline side plank', 'front lever', 'handstand',
    'isometric chest squeeze', 'l-sit on floor', 'power point plank', 'weighted front plank');
```

`muscle` is the one the exercise works most, as the caller sees it, and what weekly volume is counted by: `chest`, `lats`, `upper back`, `traps`, `lower back`, `delts`, `biceps`, `triceps`, `forearms`, `quads`, `hamstrings`, `glutes`, `calves`, `adductors` or `abs`. `muscleGroup` follows it when an exercise is created or updated with a `muscle`. It is `null` on a member's own exercise that only has a group. Migration 014 corrects the catalog descriptions that name the wrong target and takes the muscle from them; after loading the catalog into a new database, run that part of the file again (it says which).

Each set carries its own `unit`, `reps` (the default) or `seconds`: what its `repetitions` count. It is fixed when the set is made. The 1RM leaves out sets in seconds.

### Routines

| Method | Path | |
|---|---|---|
| `POST` | `/routine/create` | |
| `GET` | `/routine/getAll` | Filters: `name`, `type`, `frequency` |
| `GET` | `/routine/getById/{id}` | |
| `PATCH` | `/routine/update/{id}` | |
| `DELETE` | `/routine/delete/{id}` | Whoever may edit it. Its exercises and assignments go too; sessions that followed it stay, without the routine |
| `POST` | `/routine-exercises/add` | |
| `GET` | `/routine-exercises/byRoutine/{routineId}` | |
| `PATCH` | `/routine-exercises/updateStep/{routineId}/{exerciseId}` | If another exercise has that step, the two trade places |
| `DELETE` | `/routine-exercises/remove/{routineId}/{exerciseId}` | |
| `POST` | `/user-routines/assign` | |
| `GET` | `/user-routines/byUser/{userId}` | |
| `GET` | `/user-routines/byRoutine/{routineId}` | **A** |

### Sessions and sets

| Method | Path | |
|---|---|---|
| `POST` | `/sessions/create` | Optional `routineId`, the routine to follow |
| `GET` | `/sessions/getAll` | Filters: `userId`, `status`, `from`, `to` (RFC 3339) |
| `GET` | `/sessions/getById/{id}` | |
| `PATCH` | `/sessions/update/{id}` | `status`, `endTime`, `observations`, and `exerciseNotes`: a note per exercise, by exercise id (`{"12": "my shoulder hurt"}`), replaced whole; a blank note is dropped. Also in sync push and pull |
| `DELETE` | `/sessions/delete/{id}` | |
| `POST` | `/sets/create` | Only while the session is open. Optional `side`: `left` or `right`, for an exercise logged by side; it cannot be changed later. Optional `warmup` (`false` by default) and `weightUnit`: `kg` (the default) or `lb`; `weight` is kilos either way |
| `GET` | `/sets/getAll` | Filters: `userId`, `wsessionId`, `exerciseId` |
| `GET` | `/sets/getById/{id}` | |
| `GET` | `/sets/progress` | Parameters: `userId`, `exerciseId`, `step`, `specificDate`; optional `side` (compares sets of the same side) |
| `PATCH` | `/sets/update/{id}` | Only while the session is open |
| `DELETE` | `/sets/delete/{id}` | Only while the session is open |

### Sync

For a device that works without internet. Both act on the caller's own sessions and sets.

| Method | Path | |
|---|---|---|
| `POST` | `/sync/push` | Body: `sessions`, `sets` and `deletes`, each identified by a `clientId` (UUID) the device made up. Sets point to their session by `sessionClientId` and may carry a `side`, a `unit`, a `warmup` and a `weightUnit`. Returns how many were taken and skipped |
| `GET` | `/sync/pull` | Everything changed after `since`, the `cursor` of the previous pull (start with `0`): sessions, sets and deletions |

Rules:

- **The newer change wins.** A change older than the saved one is skipped, and the pull that follows gives the device the version that won. A device clock ahead of the server counts as now.
- **Deleted stays deleted.** A session or set that was deleted is not created again by an old device.
- **A push is all or nothing**, in one transaction. Sets of a session that does not exist, or that belongs to someone else, are skipped.
- Sync can change the sets of a finished session: the device decided while it was offline. The regular endpoints keep refusing.

Every session and set also has `clientId` and `updatedAt` in the regular endpoints.

### Users

| Method | Path | |
|---|---|---|
| `GET` | `/users/me` | |
| `PATCH` | `/users/me` | Name and last name |
| `POST` | `/users/create` | **A** |
| `GET` | `/users/getAll` | **A**. Filters: `name`, `lastName`, `email` |
| `GET` | `/users/getById/{id}` | **A** |
| `PATCH` | `/users/update/{id}` | **A** |

### Responses

The five `getAll` lists accept `page`, `limit` and `order` (`0` newest first, the default; `1` oldest first), and include `meta`:

```json
{
  "status": 200,
  "data": [],
  "meta": { "page": 1, "perPage": 10, "pageCount": 0, "totalCount": 0 }
}
```

Errors share one format:

```json
{
  "code": "BAD_REQUEST",
  "message": "Validation failed",
  "status": 400,
  "override": true,
  "errors": [{ "field": "email", "error": "is already in use" }]
}
```

### Example

```bash
curl -X POST http://localhost:8080/api/v1/sets/create \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"wsessionId": 1, "exerciseId": 1, "stepNumber": 1, "weight": 80, "repetitions": 8, "rir": 2}'
```

## Database

```mermaid
erDiagram
    user ||--o{ workout_session : performs
    user |o--o{ routine : owns
    user ||--o{ user_routine : receives
    routine ||--o{ user_routine : "is assigned in"
    routine ||--o{ routine_exercise : contains
    exercise ||--o{ routine_exercise : "appears in"
    workout_session ||--o{ exercise_set : records
    exercise ||--o{ exercise_set : "is performed in"
```

Migrations are in `internal/database/migrations`. Migration `008` adds `client_id`, `updated_at` and a change number (`sync_seq`) to sessions and sets, and a `sync_tombstone` table that remembers deletions; triggers keep them up to date, also for the regular endpoints. Migration `004` removes the local password columns: the stored passwords are not recoverable afterwards, so back up existing databases first.

## Development

| Task | Command |
|---|---|
| Run | `go run ./cmd/api` or `task run` |
| Run with live reload | `air` |
| Test | `go test ./...` |
| New migration | `task migrations:new name=<name>` |
| Format and tidy | `task tidy` |

`task` is [Task](https://taskfile.dev); creating migrations also needs the `tern` command.

Automated tests currently cover authentication and access rules (`internal/auth`).

## Known limitations

- Repetitions of `0` are rejected. A weight of `0` is a bodyweight set.
- Exercises, routines and users cannot be deleted through the API.
