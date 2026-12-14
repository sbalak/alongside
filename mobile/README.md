# Mobile

Expo parent app for iOS, Android, and web.

## Requirements

- Node.js 22.13+ and npm

## Run locally

Start the API first (`backend/`). Then:

```powershell
npm install
Copy-Item .env.example .env
npx expo start --web
```

`.env` should contain:

```env
EXPO_PUBLIC_API_BASE_URL=http://localhost:8080/api/v1
```

Only non-secret values may use the `EXPO_PUBLIC_` prefix.

## Checks

```powershell
npx tsc --noEmit
npm run lint
npm run build
```

Topic markdown under `topics/` is catalogue seed data. The app does not load those files at runtime.
