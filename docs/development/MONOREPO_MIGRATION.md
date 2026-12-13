# Monorepo migration notes

## Current layout

```
alongside/                 # this repository (rename from alongside-monorepo when cutting over)
  backend/                 # Go API — was alongside-server
  mobile/                  # Expo parent app — was alongside-client
  admin/                   # Catalogue admin — was alongside-dashboard
  infrastructure/          # Azure / IaC notes (placeholders)
  docs/                    # architecture, product, environments
  .github/workflows/       # CI + Azure deploy
```

## History import

- `git subtree` from `alongside-server` → `backend/` (includes squashed `0001_mvp.sql`, `cataloguebridge`, `resetdev`)
- `git subtree` from `alongside-client` → `mobile/`
- `git subtree` from local `alongside-dashboard` (incl. bridge/env work) → `admin/`

## Deploy cutover (Azure already exists)

Azure resources (`alongside-rg`, ACR `alongsideregistrysid`, Container App `alongside-api`, SWA) stay. Point GitHub Actions at the **new** monorepo remote.

### Backend (`backend-deploy.yml`)

1. Create/push GitHub repo (e.g. `sbalak/alongside`).
2. Copy secrets from old `alongside-server` (or recreate from Azure):
   - `ALONGSIDEAPI_AZURE_CLIENT_ID`
   - `ALONGSIDEAPI_AZURE_TENANT_ID`
   - `ALONGSIDEAPI_AZURE_SUBSCRIPTION_ID`
   - `ALONGSIDEAPI_REGISTRY_USERNAME`
   - `ALONGSIDEAPI_REGISTRY_PASSWORD`
3. Update the App Registration **federated credential** so OIDC subject matches the new repo (`repo:OWNER/alongside:ref:refs/heads/main`).
4. Disable the old AutoDeploy workflow on `alongside-server` to avoid double deploys.
5. Run **Backend deploy (ACA)** once via `workflow_dispatch` and confirm the Container App image updates.

### Mobile (`mobile-deploy.yml`)

1. Copy `AZURE_STATIC_WEB_APPS_API_TOKEN_GREEN_GROUND_08952E600` (or recreate from SWA).
2. Set repo variable `EXPO_PUBLIC_API_BASE_URL` to the DEV API base URL.
3. Disable the old client deploy workflow after the first successful monorepo SWA deploy.

Migrations against Azure SQL remain **manual** (see workflow comment).

## Legacy folder cleanup

After this monorepo is the source of truth, **close Cursor / terminals that hold these paths**, then in PowerShell:

```powershell
cd $env:USERPROFILE\Desktop\Repositories
Rename-Item alongside alongside-legacy   # old nested multi-repo layout
Rename-Item alongside-monorepo alongside # this monorepo
```

Then reopen the workspace from `Repositories\alongside\alongside.code-workspace`.

Optionally zip and delete `alongside-legacy` once you are happy. Archive standalone GitHub repos (`alongside-server`, `alongside-client`, `alongside-dashboard`) as read-only when you no longer need them for history lookups.

## Done vs leftover

| Item | Status |
|------|--------|
| Sync pushed server DEV tooling into `backend/` | Done |
| Import catalogue dashboard as `admin/` | Done |
| Launcher starts API + bridge + admin + Expo | Done |
| Explicit folder roles in README / workspace | Done |
| Push new GitHub remote + wire OIDC secrets | Owner step |
| Rename/remove legacy disk folder | Owner step (see above) |
