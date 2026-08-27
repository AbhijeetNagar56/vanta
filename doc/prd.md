# PRD – HelloDev

## Problem

- Developers (students/juniors) have scattered profiles (GitHub, LeetCode, LinkedIn).
- They struggle to deploy projects to AWS.
- No simple platform that combines **profile + network + one‑click deploys**.

## Solution

HelloDev is a SaaS that:

- Gives each user a unified technical profile.
- Lets them connect with other developers.
- Connects GitHub repos and deploys static sites to AWS S3 + CloudFront with one click.

## Target users

- CS students (2nd–4th year) and recent grads.
- Junior devs / indie builders who ship small web projects.

## Core features (MVP)

### Auth & profiles

- Email/password signup & login (JWT).
- Profile: name, bio, avatar, location, website.
- Social/CP links: LeetCode, Codeforces, LinkedIn, GitHub, portfolio.

### Networking

- Search users by username/name.
- Send/accept/remove connection requests.
- View public profiles with projects & links.

### Projects & GitHub

- Connect GitHub account (OAuth).
- List GitHub repos.
- Create projects linked to a repo (name, description, repo, live URL).

### Deployments (GitHub → AWS)

- Configure deploy per project:
  - Branch, build command, output directory.
- One‑click deploy to AWS S3 + CloudFront (static sites).
- View deployment status, logs link, and live URL.

## Success criteria (4‑month MVP)

- Functional:
  - Auth, profiles, connections, search working.
  - GitHub connect + projects working.
  - End‑to‑end deploy flow working for static sites.
  - Backend + Flutter app deployed to production URLs.
- Usage:
  - ≥10 active users.
  - ≥20 deployed projects.
- Interview readiness:
  - Clear demo video (5–8 mins).
  - README + architecture docs.
  - Ability to explain problem, solution, architecture in ≤3 mins.

## Out of scope (for now)

- VSCode‑like editor.
- Complex CI/CD for APIs (only static sites in MVP).
- Custom domains per project.
- Billing/subscriptions.
- Mobile app store releases (Flutter web + APK sharing is enough).

## References

- [Phases](./phases.md)
- [Architecture](./architecture.md)
- [Design](./design.md)
- [Rules](./rules.md)