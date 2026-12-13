# Contributing to Alongside

## Repository layout

| Folder | Role |
|--------|------|
| `backend/` | Go HTTP API, migrations, catalogue bridge, Docker image |
| `mobile/` | Expo Router parent app |
| `admin/` | Next.js catalogue admin (generate / review / approve topics) |
| `docs/` | Architecture, product spec, environment notes |
| `infrastructure/` | Cloud IaC placeholders and Azure deploy notes |

## Prerequisites

- Go 1.27+
- Node.js 22.13+ and npm
- SQL Server LocalDB for local API / admin development (Windows)

## Local development

```powershell
# Preferred: one-click from repo root
.\alongside.bat
```

Or manually:

```powershell
# API
cd backend
go run ./cmd/migrate
go run ./cmd/api

# Admin (separate terminal; needs catalogue bridge or SQL env)
cd admin
npm install
npx next dev -p 3000

# Mobile (separate terminal)
cd mobile
npm install
npx expo start
```

## Checks before opening a PR

```powershell
cd backend && gofmt -w . && go vet ./... && go test ./...
cd ../mobile && npm ci && npm run lint && npx tsc --noEmit
cd ../admin && npm ci && npm run lint
```

## Commits

- Keep backend, mobile, and admin changes scoped and reviewable.
- Schema: MVP is `backend/migrations/0001_mvp.sql`. After PROD launch, only **add** new numbered files — do not rewrite applied migrations on shared environments.
- Do not commit secrets, `.env`, or production credentials.
- Do not upgrade dependencies unless the change is explicitly requested.

## CI

GitHub Actions under `.github/workflows/` run path-filtered jobs for `backend/` and `mobile/`. Deploy workflows target existing Azure resources (Container App + Static Web Apps).
