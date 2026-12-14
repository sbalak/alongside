# Alongside

Parent-facing discovery journal. Children do not use the app.

| Folder | What it does |
|--------|----------------|
| [`backend/`](backend/) | Go REST API and SQL migrations |
| [`mobile/`](mobile/) | Expo parent app for Android, iOS, and web |
| [`admin/`](admin/) | ASP.NET Core catalogue admin (SQL + UI in one process) |
| [`.github/workflows/`](.github/workflows/) | CI and Azure deploy |

## Quick start (Windows)

```bat
alongside.bat
```

Starts LocalDB, applies migrations, API on `http://localhost:8080`, catalogue admin on `http://127.0.0.1:5080`, and Expo on `:8081`.

### Manual

```powershell
sqllocaldb start MSSQLLocalDB
sqlcmd -S "(localdb)\MSSQLLocalDB" -E -Q "IF DB_ID(N'alongside-db') IS NULL CREATE DATABASE [alongside-db]"

cd backend
Copy-Item .env.example .env
go run ./cmd/migrate
go run ./cmd/api
```

```powershell
cd admin
dotnet run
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
- Admin: `admin/appsettings.json` (`Catalogue:Environment` is `Local` or `Prod`)
- Mobile: `mobile/.env.example` (`EXPO_PUBLIC_API_BASE_URL` only)

## Checks

```powershell
cd backend; gofmt -w .; go vet ./...; go test ./...
cd ../mobile; npm ci; npm run lint; npx tsc --noEmit
cd ../admin; dotnet test tests/Alongside.Admin.Tests
```

## Deploy

GitHub Actions deploy the API to Azure Container Apps and the mobile web build to Static Web Apps. Apply SQL migrations against Azure SQL yourself before relying on a new schema. The catalogue admin is not part of that API. Point it at production only by setting `Catalogue:Environment` to `Prod`, and allow writes only with `Catalogue:AllowProdWrite` set to `true`.
