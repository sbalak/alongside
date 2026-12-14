# Admin

Local catalogue admin for The World with Me. Generate, review, and approve topic drafts. This is not the parent app, and it does not call the public Go API.

The UI and the database access live in this one ASP.NET Core process. Pages post forms back to themselves. There is no catalogue HTTP API to share with the mobile app.

## Setup

1. From `backend/`, apply migrations so `alongside-db` exists (`alongside.bat` does this).
2. Run:

```powershell
dotnet run
```

Open [http://127.0.0.1:5080](http://127.0.0.1:5080). The process refuses any listen address that is not localhost.

## Local and Prod

`appsettings.json` chooses the database:

```json
"Catalogue": {
  "Environment": "Local"
}
```

Set `Environment` to `Local` or `Prod`.

- **Local** uses Windows auth against `(localdb)\MSSQLLocalDB` / `alongside-db`.
- **Prod** uses `Catalogue:Prod:ConnectionString`. Leave that empty in git. Put the Azure SQL connection string, and the Azure OpenAI key, model, and base URL, in `appsettings.overrides.json` (copy `appsettings.overrides.example.json`). That file is gitignored.

Prod reads are allowed. Prod writes stay blocked until `Catalogue:AllowProdWrite` is `true`.

`Catalogue:Ai:BaseUrl` is the Azure OpenAI base without `/responses`, for example `https://<resource>.services.ai.azure.com/openai/v1`.
