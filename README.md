# Alongside — The World with Me

Monorepo for the parent-facing discovery journal. Children do not use the app.

| Folder | What it does |
|--------|----------------|
| [`backend/`](backend/) | Go REST API, SQL migrations, catalogue bridge, Docker image for Azure Container Apps |
| [`mobile/`](mobile/) | Expo parent app (Today, Journey, journal) — Android, iOS, and web / SWA |
| [`admin/`](admin/) | Next.js catalogue admin — generate, review, and approve topics (local DEV; not the parent UI) |
| [`docs/`](docs/) | Architecture, product/MVP spec, environments, migration notes |
| [`infrastructure/`](infrastructure/) | Azure / Terraform placeholders and deploy notes (live resources already in Azure) |
| [`.github/workflows/`](.github/workflows/) | CI and deploy: backend → ACA, mobile → Static Web Apps |

## Documentation

| Doc | Location |
|-----|----------|
| Architecture | [docs/architecture/ARCHITECTURE.md](docs/architecture/ARCHITECTURE.md) |
| Product / MVP spec | [docs/product/PROJECT_SPEC.md](docs/product/PROJECT_SPEC.md) |
| Environments | [docs/development/ENVIRONMENTS.md](docs/development/ENVIRONMENTS.md) |
| Migration / deploy cutover | [docs/development/MONOREPO_MIGRATION.md](docs/development/MONOREPO_MIGRATION.md) |

## Quick start (Windows)

```bat
alongside.bat
```

Starts LocalDB, applies migrations, API on `http://localhost:8080`, catalogue bridge on `:8090`, admin on `:3000`, Expo on `:8081`.

### Manual

```powershell
# Database once
sqllocaldb start MSSQLLocalDB
sqlcmd -S "(localdb)\MSSQLLocalDB" -E -Q "IF DB_ID(N'alongside-db') IS NULL CREATE DATABASE [alongside-db]"

cd backend
Copy-Item .env.example .env   # optional
go run ./cmd/migrate
go run ./cmd/api
# optional LocalDB helper for admin:
# go run ./cmd/cataloguebridge
```

```powershell
cd admin
npm install
Copy-Item .env.example .env   # set bridge / SQL / OpenAI as needed
npx next dev -p 3000
```

```powershell
cd mobile
npm install
# EXPO_PUBLIC_API_BASE_URL=http://localhost:8080/api/v1
npx expo start --web
```

### Build from repo root

```powershell
go build -o bin/alongside-api ./backend/cmd/api
docker build -f backend/Dockerfile -t alongside-api .
```

## Configuration

- Backend: `backend/.env.example` — SQL Server, `DEV_AUTH_ENABLED`, `AI_PROVIDER`, etc.
- Admin: `admin/.env.example` — catalogue bridge URL or SQL + Azure OpenAI (server-side only).
- Mobile: `mobile/.env.example` — `EXPO_PUBLIC_API_BASE_URL` only (no secrets in `EXPO_PUBLIC_`).

## Git history

`backend/`, `mobile/`, and `admin/` were imported with `git subtree` so commit history is preserved under those prefixes. Original repos can be archived after cutover.

## Publishing

Push this monorepo to `https://github.com/sbalak/alongside` (or your chosen name), then wire Azure OIDC secrets as described in [MONOREPO_MIGRATION.md](docs/development/MONOREPO_MIGRATION.md).

```powershell
git branch -M main
git remote add origin https://github.com/sbalak/alongside.git
git push -u origin main
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for day-to-day development.
