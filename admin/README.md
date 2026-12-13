# Admin — catalogue dashboard

Next.js **internal** admin for the topic catalogue. Generate, review, and approve drafts. This is **not** the parent-facing app (`mobile/`).

Route handlers under `src/app/api/*` run only on your machine. For local DEV they talk to LocalDB through the Go **catalogue bridge** (`backend/cmd/cataloguebridge` on `:8090`). They can also use Azure SQL + Azure OpenAI when configured.

## Setup

1. From `backend/`, apply migrations (`go run ./cmd/migrate`) and start the bridge (`go run ./cmd/cataloguebridge`) — or use root `alongside.bat`.
2. Copy `.env.example` → `.env`. For local DEV prefer:
   - `ALONGSIDE_ENV=dev`
   - `CATALOGUE_BRIDGE_URL=http://127.0.0.1:8090`
3. Install and run:

```bash
npm install
npm run dev
```

Open [http://localhost:3000](http://localhost:3000).

## Flow

1. **Overview** — counts by age / world / status; coverage for ages 3–10.
2. **Generate** — estimate tokens/USD for one age window, then create **draft** topics.
3. **Topics** — filter; **Approve** sets live for Today. Reject keeps them out of the app.
4. **Runs** — generation job history.

## Notes

- Secrets stay in local `.env` (server-side routes only).
- Do not point this admin at PROD unless reviewing with `ALLOW_PROD_WRITE=true`.
- Parent product UI lives in [`../mobile`](../mobile). API lives in [`../backend`](../backend).
