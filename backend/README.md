# Backend

Go API, migrations, and DEV reset.

## Requirements

- Go 1.27+
- LocalDB `(localdb)\MSSQLLocalDB`, or hosted SQL with `SQLSERVER_AUTH=sql`

## Run locally

```powershell
sqllocaldb start MSSQLLocalDB
sqlcmd -S "(localdb)\MSSQLLocalDB" -E -Q "IF DB_ID(N'alongside-db') IS NULL CREATE DATABASE [alongside-db]"
Copy-Item .env.example .env
go run ./cmd/migrate
go run ./cmd/api
```

The catalogue admin is the ASP.NET Core app in `admin/`. It talks to SQL itself and is not part of this API.

Health: `GET http://localhost:8080/health`  
Readiness: `GET http://localhost:8080/ready`

```powershell
go test ./...
```

## Docker (from repo root)

```powershell
docker build -f backend/Dockerfile -t alongside-api .
```

## Seed approved topics

Optional. Loads approved markdown from `mobile/topics` into SQL Server.

```powershell
go run ./cmd/seedtopics
```

## Reset local DEV database

Requires `APP_ENV=development` and `RESET_DEV_DB=YES`. Do not use on production.

```powershell
$env:APP_ENV = "development"
$env:RESET_DEV_DB = "YES"
go run ./cmd/resetdev
```
