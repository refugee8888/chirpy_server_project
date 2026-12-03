# Chirpy

Chirpy is a small Twitter-like REST API written in Go. It lets users sign up, log in, and post short
messages ("chirps"), backed by a PostgreSQL database. It includes JWT-based access tokens, long-lived
refresh tokens, a mock payment-provider webhook for upgrading accounts, and a simple admin/metrics panel.

This project follows the structure of the [boot.dev](https://boot.dev) "Learn Web Servers" / "Learn CI/CD"
Go course.

## Features

- User signup, login, and profile updates with Argon2id password hashing
- JWT access tokens + opaque refresh tokens (with revocation) for authentication
- Create, list, fetch, and delete chirps (140 character limit, basic profanity filter)
- Filter chirps by author (`author_id` query param)
- Webhook endpoint for upgrading a user to "Chirpy Red" (API-key authenticated)
- Admin endpoints for server hit metrics and resetting dev data
- Static file server for `index.html` / `assets/`

## Tech stack

- [Go](https://go.dev) 1.22 (standard `net/http`, no external web framework)
- [PostgreSQL](https://www.postgresql.org/) via [`lib/pq`](https://github.com/lib/pq)
- [sqlc](https://sqlc.dev) for generating type-safe Go code from SQL (`internal/database`)
- [goose](https://github.com/pressly/goose)-style SQL migrations (`sql/schema`)
- [golang-jwt/jwt](https://github.com/golang-jwt/jwt) for JWT access tokens
- [alexedwards/argon2id](https://github.com/alexedwards/argon2id) for password hashing
- [google/uuid](https://github.com/google/uuid) for IDs
- [joho/godotenv](https://github.com/joho/godotenv) for loading `.env` config

## Project structure

```
.
├── main.go                 # entrypoint: env/config loading, routes, HTTP server
├── handlers.go              # all HTTP handler functions
├── internal/
│   ├── auth/                # password hashing, JWT, bearer/API key header parsing
│   └── database/            # sqlc-generated DB models and queries
├── sql/
│   ├── schema/               # numbered SQL migrations (goose format)
│   └── queries/              # hand-written SQL used to generate internal/database
├── sqlc.yaml                 # sqlc configuration
├── assets/                   # static assets served under /app
├── index.html                 # static landing page served under /app
└── .env                       # local environment configuration (not committed)
```

## Data model

- **users** — `id`, `created_at`, `updated_at`, `email` (unique), `hashed_password`, `is_chirpy_red`
- **chirps** — `id`, `created_at`, `updated_at`, `body`, `user_id` (FK → users, cascade delete)
- **refresh_tokens** — `token` (PK), `created_at`, `updated_at`, `user_id` (FK → users, cascade delete),
  `expires_at`, `revoked_at`

## Prerequisites

- Go 1.22+
- A running PostgreSQL instance
- (Optional, for schema changes) [`goose`](https://github.com/pressly/goose) and
  [`sqlc`](https://docs.sqlc.dev/en/latest/overview/install.html) CLIs

## Configuration

Create a `.env` file in the project root (this file is git-ignored):

```env
DB_URL=postgres://<user>:<password>@localhost:5432/chirpy?sslmode=disable
PLATFORM=dev
JWT_SECRET=<a long random secret used to sign JWTs>
POLKA_KEY=<shared secret for the /api/polka/webhooks endpoint>
```

- `DB_URL` — PostgreSQL connection string.
- `PLATFORM` — set to `dev` to allow the `/admin/reset` endpoint to wipe user data; any other value
  disables it.
- `JWT_SECRET` — HMAC secret used to sign and verify access tokens.
- `POLKA_KEY` — the API key expected (as `Authorization: ApiKey <key>`) on the webhook endpoint.

## Database setup

1. Create a PostgreSQL database for the project.
2. Apply the migrations in `sql/schema` in order (using `goose postgres "$DB_URL" up` from that
   directory, or by running each file manually).
3. (Optional) If you change `sql/queries` or `sql/schema`, regenerate `internal/database` with:
   ```sh
   sqlc generate
   ```

## Running the server

```sh
go run .
```

The server listens on `:8080`. The static site (`index.html`, `assets/`) is served from `/app/`, e.g.
`http://localhost:8080/app/`.

## Running tests

```sh
go test ./...
```

## API reference

All request/response bodies are JSON unless noted. Protected endpoints expect
`Authorization: Bearer <jwt>` unless otherwise specified.

### Health & admin

| Method | Path             | Auth | Description                                             |
|--------|------------------|------|-----------------------------------------------------------|
| GET    | `/api/healthz`   | none | Liveness check, returns `200 OK`                          |
| GET    | `/admin/metrics` | none | HTML page showing the file-server hit count               |
| POST   | `/admin/reset`   | none | Dev-only: resets hit count and deletes all users (`PLATFORM=dev`) |

### Users & auth

| Method | Path          | Auth            | Description                                   |
|--------|---------------|-----------------|------------------------------------------------|
| POST   | `/api/users`  | none            | Create a user — body: `{ "email", "password" }` |
| PUT    | `/api/users`  | Bearer JWT      | Update the logged-in user's email/password      |
| POST   | `/api/login`  | none            | Log in — body: `{ "email", "password" }`; returns user + access/refresh tokens |
| POST   | `/api/refresh`| Bearer refresh token | Issue a new JWT access token from a valid refresh token |
| POST   | `/api/revoke` | Bearer refresh token | Revoke a refresh token                        |

### Chirps

| Method | Path                    | Auth       | Description                                              |
|--------|-------------------------|------------|-------------------------------------------------------------|
| POST   | `/api/chirps`           | Bearer JWT | Create a chirp — body: `{ "body" }` (max 140 chars)        |
| GET    | `/api/chirps`           | none       | List all chirps; optional `?author_id=<uuid>` filter        |
| GET    | `/api/chirps/{chirpID}` | none       | Fetch a single chirp by ID                                  |
| DELETE | `/api/chirps/{chirpID}` | Bearer JWT | Delete a chirp (only by its author)                         |

### Webhooks

| Method | Path                     | Auth            | Description                                                     |
|--------|--------------------------|-----------------|--------------------------------------------------------------------|
| POST   | `/api/polka/webhooks`    | `ApiKey` header | Upgrades a user to Chirpy Red on a `user.upgraded` event           |

Example webhook payload:

```json
{
  "event": "user.upgraded",
  "data": { "user_id": "a uuid" }
}
```

## Auth model

- Passwords are hashed with Argon2id (`internal/auth.HashPassword` / `CheckPasswordHash`).
- On login, the server issues:
  - a short-lived **JWT access token** (`Authorization: Bearer <jwt>`), signed with `JWT_SECRET`
  - a long-lived, randomly generated **refresh token** stored in the `refresh_tokens` table
- `POST /api/refresh` exchanges a valid, non-revoked, non-expired refresh token for a new JWT.
- `POST /api/revoke` marks a refresh token as revoked, logging the user out of that session.
- The webhook endpoint uses a separate shared-secret scheme (`Authorization: ApiKey <key>`) instead
  of JWTs, since it's called by an external service rather than a logged-in user.
