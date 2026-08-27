# Design (UI/UX)

## Design principles

- **Simple:** Minimal clicks for core flows.
- **Clear:** Obvious primary actions (Connect, Deploy).
- **Consistent:** Reuse components, colors, typography.
- **Responsive:** Works on mobile + web.

## Core screens

### Auth

- Login
- Register
- (Optional) Forgot password

### Profile

- View profile (avatar, name, bio, links, projects, connections)
- Edit profile
- Social/CP links editor

### Network

- Search users
- User list (results)
- Connection requests (sent/received)
- Connections list

### Projects

- My projects list
- Project detail (description, repo, live URL, deployments)
- Create/edit project
- GitHub repo selector

### Deployments

- Deploy settings per project (branch, build command, output dir)
- Deploy button + status
- Deployments list (status, time, logs link, live URL)

## Visual style (MVP)

- Light theme first.
- Primary color: one accent (e.g., blue/indigo).
- Simple component set:
  - App bar, cards, buttons, inputs, lists, dialogs.
- Use Flutter’s Material 3 defaults; customize minimally.

## UX rules

- Loading states for all async actions (especially deploys).
- Error messages are specific and actionable.
- Success feedback (snackbar/toast) after important actions:
  - Profile saved
  - Connection sent/accepted
  - Deploy triggered
  - Deploy succeeded/failed