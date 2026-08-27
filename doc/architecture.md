# Architecture

## High‑level components

- **Flutter app** (mobile + web)
  - Auth, profiles, connections, search.
  - Projects & deployment UI.
  - Calls Go backend via REST.

- **Go backend** (REST API)
  - Auth (JWT, GitHub OAuth).
  - Profiles, connections, search.
  - Projects, GitHub integration.
  - Deployment orchestration (GitHub → AWS).

- **PostgreSQL**
  - Users, profiles, social_links.
  - Connections, projects, deployments, audit_logs.

- **AWS**
  - Go API: ECS Fargate or EC2.
  - DB: RDS PostgreSQL.
  - User deploys: S3 + CloudFront (static sites).
  - CI/CD: GitHub Actions → AWS.

## Data flow (key flows)

### Auth & profile

1. Flutter → Go: register/login.
2. Go validates, issues JWT.
3. Flutter stores token, calls profile endpoints.
4. Go reads/writes PostgreSQL.

### GitHub connect & projects

1. User clicks “Connect GitHub” → OAuth flow.
2. Go stores GitHub token (linked to user).
3. Go lists repos via GitHub API.
4. User creates project, selects repo.

### Deploy flow

1. User configures deploy (branch, build, output).
2. User clicks “Deploy”.
3. Go triggers pipeline (GitHub Actions or CodePipeline).
4. Pipeline builds & uploads to S3, invalidates CloudFront.
5. Go tracks status, updates DB.
6. Flutter shows status + live URL.

## Key design decisions

- Single backend for web + mobile.
- JWT stateless auth with refresh tokens.
- GitHub Actions in user repos for builds (MVP).
- Path‑based URLs for deployed apps (avoid per‑project domains in MVP).