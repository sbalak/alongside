# Architecture notes

Phase 1 adds development sign-in and family data. Topic selection, lessons, and the journal stay out until their phases.

## Layout

The Go API lives in `backend/` inside the [alongside](https://github.com/sbalak/alongside) monorepo. The Expo client for Android, iOS, and web is `mobile/` in the same repo. Catalogue admin (internal) is `admin/`. There is no separate public web frontend for parents.

The Go module path is `github.com/sbalak/alongside/backend`.

## HTTP

The API uses the standard library `net/http`. A larger router is unnecessary while the surface is two endpoints.

Successful and failed responses share one envelope:

```json
{ "data": {}, "error": null }
```

```json
{ "data": null, "error": { "code": "VALIDATION_ERROR", "message": "Please check the supplied details." } }
```

Clients never receive stack traces, SQL errors, or provider payloads.

`GET /health` means the process is running. It does not check a database.

`GET /ready` means the API can serve family data. With no SQL Server settings it returns HTTP 503 and `database: "not_configured"`. When settings are present it pings SQL Server and reports `connected` only after that ping succeeds.

Versioned product routes will live under `/api/v1` from Phase 1. Health and readiness stay at the root so a host can probe them without the API prefix.

Each request gets an `X-Request-ID`. The server reuses an incoming ID when the client sends one, and generates one otherwise. Logs include that ID and do not include journal text, child names, or secrets.

## Configuration

Settings come from the process environment. If `.env` exists in `backend/`, it fills in variables that are not already set. Real values stay on the developer machine.

SQL Server uses discrete settings. A `DATABASE_URL` is not used.

Local development uses `(localdb)\MSSQLLocalDB` and Windows Authentication. That mode is allowed only when `APP_ENV=development` and the host is local. LocalDB's named pipe changes every time the instance starts, so the API asks `sqllocaldb` for the current pipe and does not store it. No username or password is used.

A hosted server uses `SQLSERVER_AUTH=sql` with `SQLSERVER_USER` and `SQLSERVER_PASSWORD` supplied by that environment. Encryption must be on outside development. Production passwords are never written into the repository.

`DEV_AUTH_ENABLED` turns on email sign-in without a password. The process refuses to start when that flag is true and `APP_ENV` is not `development`. The session is an HTTP-only cookie. Its raw value is not stored; SQL Server keeps only a hash in `Sessions`. A parent is resolved from that cookie. Request bodies are never trusted for a user or family id.

Migrations live in `backend/migrations/` and are applied with `go run ./cmd/migrate` from `backend/`. The API does not migrate on startup.

Deleting an account is not a screen yet. When it is added, it removes that parent's sessions and membership. If they are the only member, it also removes the family, its children, and their interests. Child names and dates of birth are not written to logs.

`AI_PROVIDER` defaults to `mock`. No provider key is read by the Phase 0 server for a network call. Keys, when they exist later, belong only in this server's environment variables.

## Client

The app lives in `mobile/`. It uses Expo SDK 58 and Expo Router. Routes live in `mobile/src/app`. The client sends the session cookie and does not store it. The selected child is remembered only as an id. Topic eligibility and lesson caching stay on this API.

## Data that is not here yet

Topics, lesson content, and journal entries are not migrated yet. The schema for those tables remains in [docs/product/PROJECT_SPEC.md](../product/PROJECT_SPEC.md).
