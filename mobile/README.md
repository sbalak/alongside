# Mobile — Expo parent app

Calm, parent-facing discovery journal for iOS, Android, and web (Expo Router). Deployed to Azure Static Web Apps for web.

This app lives in the [alongside](https://github.com/sbalak/alongside) monorepo under `mobile/`. Go API: [`../backend`](../backend). Catalogue admin: [`../admin`](../admin).

- Product spec: [docs/product/PROJECT_SPEC.md](../docs/product/PROJECT_SPEC.md)
- Root setup: [README.md](../README.md)

## Requirements

- Node.js 22.13+ and npm (Expo SDK 58)

## Run locally

From this directory (`mobile/`):

```powershell
npm install
npx expo start --web
```

Configure the API URL in `.env` (see `.env.example`):

```env
EXPO_PUBLIC_API_BASE_URL=http://localhost:8080/api/v1
```

Only non-secret values may use the `EXPO_PUBLIC_` prefix.

## Scripts

```powershell
npm run lint
npm run build          # expo export --platform web
```

## Catalogue topics

Topic markdown seeds live under `topics/` in this package. They are not loaded by the mobile app at runtime.