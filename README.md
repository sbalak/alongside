# Alongside

Parent-facing discovery journal. Children do not use the app.

| Folder | What it does |
|--------|----------------|
| [`backend/`](backend/) | Go REST API, SQL migrations, catalogue bridge |
| [`mobile/`](mobile/) | Expo parent app for Android, iOS, and web |
| [`admin/`](admin/) | Local Next.js catalogue admin |
| [`.github/workflows/`](.github/workflows/) | CI and Azure deploy |

## Quick start (Windows)

```bat
alongside.bat
```

Starts LocalDB, applies migrations, API on `http://localhost:8080`, catalogue bridge on `:8090`, admin on `:3000`, and Expo on `:8081`.

### Manual

```powershell
sqllocaldb start MSSQLLocalDB
sqlcmd -S "(localdb)\MSSQLLocalDB" -E -Q "IF DB_ID(N'alongside-db') IS NULL CREATE DATABASE [alongside-db]"

cd backend
Copy-Item .env.example .env
go run ./cmd/migrate
go run ./cmd/api
# optional LocalDB helper for admin:
# go run ./cmd/cataloguebridge
```

```powershell
cd admin
npm install
Copy-Item .env.example .env
npx next dev -p 3000
```

```powershell
cd mobile
npm install
Copy-Item .env.example .env
npx expo start --web
```

## Build

```powershell
go build -o bin/alongside-api ./backend/cmd/api
docker build -f backend/Dockerfile -t alongside-api .
```

## Configuration

- Backend: `backend/.env.example`
- Admin: `admin/.env.example`
- Mobile: `mobile/.env.example` (`EXPO_PUBLIC_API_BASE_URL` only)

## Checks

```powershell
cd backend; gofmt -w .; go vet ./...; go test ./...
cd ../mobile; npm ci; npm run lint; npx tsc --noEmit
cd ../admin; npm ci; npm run lint
```

## Deploy

GitHub Actions deploy the API to Azure Container Apps and the mobile web build to Static Web Apps. Apply SQL migrations against Azure SQL yourself before relying on a new schema. Do not point admin at production unless `ALLOW_PROD_WRITE=true`.
