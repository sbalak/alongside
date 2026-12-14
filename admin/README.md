# Admin

Local Next.js catalogue dashboard. Generate, review, and approve topic drafts. This is not the parent app.

## Setup

1. From `backend/`, apply migrations and start the catalogue bridge, or use root `alongside.bat`.
2. Copy `.env.example` to `.env`. For local DEV:
   - `ALONGSIDE_ENV=dev`
   - `CATALOGUE_BRIDGE_URL=http://127.0.0.1:8090`
3. Install and run:

```powershell
npm install
npm run dev
```

Open [http://localhost:3000](http://localhost:3000).

Secrets stay in local `.env`. Do not point this admin at production unless `ALLOW_PROD_WRITE=true`.
