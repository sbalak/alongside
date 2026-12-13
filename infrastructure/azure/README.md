# Azure infrastructure

Live DEV resources already exist (created from the original single-repo deploys):

| Resource | Name / notes |
|----------|----------------|
| Resource group | `alongside-rg` |
| Container Registry | `alongsideregistrysid.azurecr.io` |
| API | Container App `alongside-api` |
| Database | Azure SQL `alongside-data` |
| Parent web | Azure Static Web Apps (mobile export) |

This folder is reserved for future Bicep/Terraform. Provisioning is **not** checked in yet.

## How GitHub Actions deploys the backend

Workflow: [`.github/workflows/backend-deploy.yml`](../../.github/workflows/backend-deploy.yml)

1. Trigger: push to `main` touching `backend/**`, or manual `workflow_dispatch`.
2. `azure/login` with OIDC using secrets `ALONGSIDEAPI_AZURE_*`.
3. `azure/container-apps-deploy-action` builds `backend/Dockerfile` from the **repo root**, pushes `alongsideregistrysid.azurecr.io/alongside-api:<sha>`, updates Container App `alongside-api` in `alongside-rg`.
4. SQL migrations are **not** auto-applied — run migrate manually against Azure SQL before relying on new schema.

Mobile deploy is separate: [`.github/workflows/mobile-deploy.yml`](../../.github/workflows/mobile-deploy.yml) → Static Web Apps.

Cutover checklist (new monorepo remote + OIDC): [docs/development/MONOREPO_MIGRATION.md](../../docs/development/MONOREPO_MIGRATION.md).
