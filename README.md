# drivago-user

Go/Gin service with PostgreSQL persistence.

## Run with Docker Compose

1. Copy `.env.example` to `.env` and set a unique, strong `DB_PASSWORD`.
2. Start the service with `docker compose up --build -d`.
3. Check startup with `docker compose ps` and logs with `docker compose logs -f app`.

The app is published on `127.0.0.1:8080` by default so a host reverse proxy can
reach it without exposing the app port publicly. Override the host port with
`PUBLISH_PORT`; use `BIND_ADDRESS` only when intentionally changing the
interface. PostgreSQL is available only on the private Compose network and
persists data in the `postgres_data` volume. The app waits for PostgreSQL's
health check and exposes `/healthz` (liveness) and `/readyz` (database readiness).

The Compose setup disables PostgreSQL TLS only for traffic on its private,
single-host Docker network. For a managed or externally hosted database, set
`DB_SSLMODE` to `verify-full` and provide the appropriate CA configuration.
Do not use the example password in production. For production deployments, inject
credentials from your host's secret manager instead of storing them in `.env`.
Terminate public TLS at a trusted reverse proxy and restrict inbound traffic to
that proxy.

## Run locally

The service requires `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, and
`DB_NAME`, and `JWT_SECRET` (at least 32 bytes). `DB_SSLMODE` defaults to
`require`, `PORT` defaults to `8080`, and `LOG_LEVEL` defaults to `info`. Set
`GOOGLE_CLIENT_ID` to the OAuth client ID used as the Google ID-token audience
to enable Google registration and sign-in. Use a unique random `JWT_SECRET`;
load it from your secret manager in production.

```powershell
$env:DB_HOST = "localhost"
$env:DB_PORT = "5432"
$env:DB_USER = "drivago"
$env:DB_PASSWORD = "your-local-password"
$env:DB_NAME = "drivago"
$env:DB_SSLMODE = "disable"
$jwtBytes = New-Object byte[] 32
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
$rng.GetBytes($jwtBytes)
$rng.Dispose()
$env:JWT_SECRET = [Convert]::ToBase64String($jwtBytes)
$env:GOOGLE_CLIENT_ID = "your-google-oauth-client-id"
go run ./cmd
```

## Registration and profile completion

The password and Google auth endpoints create minimal user or driver accounts;
the profile endpoints complete the account in a separate step. Google ID tokens
are validated against `GOOGLE_CLIENT_ID`. A Google identity is linked to an
existing local account only when its local identity is verified (or the account
has no password and no unverified local identity). Unverified local accounts
must sign in through their existing credentials before Google can be linked.

Sign-in is available at `POST /auth/signin/password` and
`POST /auth/signin/google`. Successful sign-in returns a 15-minute JWT access
token and the user profile. The Google sign-in endpoint accepts only an
already-linked Google identity; use Google registration for first-time account
creation or linking.

The other endpoints are `POST /auth/register/password`,
`POST /auth/register/google`, `POST /auth/register/driver/password`,
`POST /auth/register/driver/google`, `PATCH /users/me/profile`, and
`PATCH /users/me/driver-profile`.

`PATCH /users/me/profile` and `PATCH /users/me/driver-profile` require trusted
authentication. Send the sign-in access token in the `Authorization: Bearer
<access_token>` header; the built-in JWT middleware validates it and supplies
the authenticated `user_id`. There is no refresh-token endpoint, so users must
sign in again after the access token expires.

## Swagger API documentation

The Swagger UI is served at `/swagger/index.html` when the application is
running. Generate or refresh the OpenAPI files after changing endpoint
annotations:

```powershell
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -d ./cmd,./api/route,./internal/handler,./internal/dto,./internal/response -g main.go -o docs
```

For local development, open `http://localhost:8080/swagger/index.html` (adjust
the port if `PORT` is different). The generated `docs` package is imported by
the router, so commit its updated files with the endpoint changes.

## Database migrations (Flyway)

The PostgreSQL service remains the only service in Compose. Run Flyway as a
one-off Docker container from the project root:

1. Start PostgreSQL:

   ```powershell
   docker compose up -d db
   ```

2. Create a versioned SQL migration in `db/migration`, for example
   `V1__create_users.sql`. Use Flyway's `V<version>__<description>.sql` naming
   convention and put the schema changes in that file.

3. Set Flyway's connection settings using the corresponding values from `.env`.
   The password prompt keeps it out of PowerShell command history:

   ```powershell
   New-Item -ItemType Directory -Force db\migration | Out-Null
   $DbName = Read-Host "DB_NAME from .env"
   $env:FLYWAY_URL = "jdbc:postgresql://host.docker.internal:5433/$DbName?sslmode=disable"
   $env:FLYWAY_USER = Read-Host "DB_USER from .env"
   $env:FLYWAY_PASSWORD = Read-Host "DB_PASSWORD from .env"
   ```

   If the host port differs from `5433`, update the port in `FLYWAY_URL`.

4. Apply pending migrations:

   ```powershell
   docker run --rm `
     -e FLYWAY_URL `
     -e FLYWAY_USER `
     -e FLYWAY_PASSWORD `
     -v "${PWD}\db\migration:/flyway/sql" `
     redgate/flyway:11 migrate
   ```

Flyway creates and maintains its `flyway_schema_history` table. Commit each
versioned migration and add a new version for subsequent schema changes; do not
edit a migration after it has been applied to a shared database.

## Checks

```powershell
go test -race ./...
go vet ./...
docker compose config
docker compose build
```

