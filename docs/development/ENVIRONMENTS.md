# Alongside environments

Today there is **one Azure stack**. Treat it as **DEV** until a separate PROD resource group exists. Local laptop = **DEV (local)**.

| | DEV (local) — default | DEV (Azure) | PROD (future) |
|--|----------------------|-------------|----------------|
| Launcher | repo-root `alongside.bat` | — | controlled deploy |
| API `APP_ENV` | `development` | `development` or dedicated slot | `production` |
| Database | LocalDB `alongside-db` | Azure SQL `alongside-data` | Separate DB, e.g. `alongside-data-prod` |
| API host | `localhost:8080` | Container App `alongside-api` | Separate Container App |
| Catalogue bridge | `127.0.0.1:8090` (LocalDB helper) | not used | not used |
| Client | Expo → `localhost:8080` | SWA → DEV API | Separate SWA + PROD API URL |
| Admin dashboard | `localhost:3000` via bridge (`admin/`) | optional direct SQL | `ALONGSIDE_ENV=prod` + `ALLOW_PROD_WRITE=true` |
| AI | mock or Azure OpenAI | Azure OpenAI | Azure OpenAI |

## Local one-click

From the repository root:

```bat
alongside.bat
```

Starts LocalDB, migrations, API `:8080`, catalogue bridge `:8090`, admin `:3000`, Expo `:8081`. Closing that window (or Ctrl+C) stops them all.

Override admin location with `ALONGSIDE_DASHBOARD_PATH` if needed (defaults to `admin/`).

## Rules

1. **Never wipe PROD.** `go run ./cmd/resetdev` (from `backend/`) requires `APP_ENV=development` and `RESET_DEV_DB=YES`.
2. **Schema changes:** edit/add migrations under `backend/migrations/` → apply on DEV → smoke test → promote to PROD with an explicit migrate against PROD credentials.
3. **Migrations are squashed to** `backend/migrations/0001_mvp.sql` for MVP. After PROD launch, only add new files (`0002_…`); do not rewrite `0001_mvp.sql` on live PROD.
4. **Admin** (`admin/`) uses the localhost catalogue bridge for LocalDB (or direct SQL if configured). It is not the public parent API. Set `ALONGSIDE_ENV=dev`.

## Reset DEV and re-apply MVP schema

```powershell
cd backend
$env:APP_ENV = "development"
$env:RESET_DEV_DB = "YES"
# Use the same SQLSERVER_* as the DEV database you intend to wipe
go run ./cmd/resetdev
```

## Promote to PROD (controlled)

1. Merge + tag the release on this monorepo.
2. Apply migrations with PROD SQL credentials only (`APP_ENV=production`, never `RESET_DEV_DB`).
3. Deploy API Container App (`backend-deploy.yml`), then SWA (`mobile-deploy.yml`) with `EXPO_PUBLIC_API_BASE_URL` pointing at PROD.
4. Do not point the admin dashboard at PROD unless reviewing with `ALLOW_PROD_WRITE=true`.
