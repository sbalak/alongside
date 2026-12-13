# Backend — Go API + migrations

Parent-facing discovery journal API (Go modular monolith). Also hosts:

- `cmd/api` — public REST API
- `cmd/migrate` / `cmd/resetdev` — schema apply and guarded local DEV reset
- `cmd/cataloguebridge` — LocalDB helper for [`../admin`](../admin) on `:8090`
- `cmd/seedtopics` — optional markdown → DB seed

This package lives in the [alongside](https://github.com/sbalak/alongside) monorepo. Parent UI: [`../mobile`](../mobile). Catalogue admin: [`../admin`](../admin).

- Architecture: [docs/architecture/ARCHITECTURE.md](../docs/architecture/ARCHITECTURE.md)
- Product spec: [docs/product/PROJECT_SPEC.md](../docs/product/PROJECT_SPEC.md)
- Environments: [docs/development/ENVIRONMENTS.md](../docs/development/ENVIRONMENTS.md)

## Requirements

- Go 1.27 or newer
- LocalDB `(localdb)\MSSQLLocalDB` for local SQL Server (Windows Authentication), or hosted SQL with `SQLSERVER_AUTH=sql`

## Run locally

From this directory (`backend/`):

```powershell
sqllocaldb start MSSQLLocalDB
sqlcmd -S "(localdb)\MSSQLLocalDB" -E -Q "IF DB_ID(N'alongside-db') IS NULL CREATE DATABASE [alongside-db]"
Copy-Item .env.example .env   # if needed
go run ./cmd/migrate
go run ./cmd/api
```

From the monorepo root you can build the API binary with:

```powershell
go build -o bin/alongside-api ./backend/cmd/api
```

Health: `GET http://localhost:8080/health`  
Readiness: `GET http://localhost:8080/ready`

```powershell
go test ./...
```

## Docker (monorepo root)

```powershell
cd ..   # monorepo root
docker build -f backend/Dockerfile -t alongside-api .
```

## Module path

`github.com/sbalak/alongside/backend`