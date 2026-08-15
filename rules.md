# Rules (coding & workflow)

## General

- Work only on weekends; keep scope tight.
- Always refer to `prd.md` and `phases.md` before adding features.
- If unsure, prefer simpler solution that ships.

## Git workflow

- `main` – always deployable.
- Feature branches: `feat/auth`, `feat/profiles`, `feat/deploy`, etc.
- Commit messages:
  - `feat: add login screen`
  - `fix: handle 401 on profile fetch`
  - `refactor: extract auth service`
- PRs (even if self‑reviewed) for non‑trivial changes.

## Backend (Go)

- Clean modular structure:
  - `cmd/api`, `internal/handlers`, `internal/services`, `internal/repositories`, `pkg/*`.
- Use:
  - `gin` or `echo` for HTTP.
  - `sqlx` or `gorm` for DB.
  - Migrations via `golang-migrate` or `goose`.
- Validate all inputs; return consistent error format.
- No secrets in code; use env vars.

## Frontend (Flutter)

- Use:
  - `dio` for HTTP.
  - `flutter_riverpod` or `flutter_bloc` for state.
  - `go_router` for navigation.
- Separate:
  - `features/*` (auth, profile, connections, projects, deployments).
  - `shared/` (widgets, services, theme).
- Avoid business logic in widgets; keep UI thin.

## Quality

- Write tests for:
  - Auth flows.
  - Key API endpoints.
  - Deployment orchestration logic.
- Minimum manual test checklist before each deploy:
  - Register → login → profile → connect GitHub → create project → deploy.

## Security

- HTTPS everywhere.
- Hash passwords (bcrypt).
- Least‑privilege IAM on AWS.
- Don’t log secrets or tokens.