# GoStream frontend

React + Vite. Run commands from `frontend/`.

```sh
npm install
npm run dev
```

## Pages and shared UI

The home page at `/` shows Shorts and Explore. Guests can open the account
menu to sign in or register. Signed-in users can open `/profile` to see
their name, email and uploaded video titles, or sign out. A guest who
visits `/profile` directly returns to the home page.

`src/app/App.jsx` nests both routes under `MainLayout`. The layout keeps
the session, theme, sidebar and search state while the route changes.
It passes the session and search state to child routes through React Router's
outlet context. Login and registration use `AuthLayout`.

Reuse `Brand`, `Icon`, `Header`, `Sidebar` and `AccountMenu` from
`src/shared/components/`. Global colors and typography live in
`src/app/styles.css`. Keep shared layout rules in `MainLayout.css` and
page-specific styles beside their page components.

The home feed and search show empty states. Upload, playback and thumbnail
generation are not implemented. Profile cards use a shared video icon.

## Authentication API

Use Docker Compose from the repository root for the full login flow at
http://localhost:3000. For Vite, run the Compose stack and use
`API_PROXY_TARGET=http://localhost:3000 npm run dev -- --port 3001`.
The registered callback and authenticated session page use port 3000.

React redirects the browser to GET /api/auth/login or GET /api/auth/register.
Keycloak collects credentials. Go handles GET /api/auth/callback and sets
an HttpOnly cookie. GET /api/v1/users/me returns the current profile or 401.
Opening the profile requests `GET /api/v1/users/me?include=uploads`.
An empty list and a failed request have separate messages. A 401 clears
the displayed profile and returns the user to the home page.

POST /api/auth/logout ends the GoStream session. Password recovery requires
additional Keycloak email configuration.

## Account settings

Open the app through Nginx at http://localhost:3000 for account changes.
The gateway checks the browser Origin against the configured callback origin.
Save a GoStream display name directly on the profile. Use **Change email** or
**Change password** to continue in Keycloak. The new email becomes the login
address. See [gateway setup](../backend/api-gateway/README.md#account-settings)
for existing realms.

## Code quality

- `npm run format` — format JavaScript, JSX, CSS, HTML and JSON with Prettier.
- `npm run format:check` — check formatting without changing files.
- `npm run lint` — check JavaScript and React rules with ESLint.
- `npm run lint:fix` — apply available ESLint fixes.
- `npm run test` — run authentication redirect and session tests (Vitest + Testing Library).
- `npm run test:watch` — rerun tests while editing.
- `npm run check` — check formatting, lint, tests and build.

Install the recommended VS Code extensions: Prettier and ESLint. Workspace settings
in `../.vscode/` enable formatting on save and point ESLint at this frontend.
Open either the repository root or `frontend/`; when opening only `frontend/`,
select Prettier as the default formatter and enable Format On Save in VS Code.

Prettier controls formatting; ESLint checks code quality. `eslint-config-prettier`
disables conflicting style rules. `.editorconfig` sets two-space indentation and LF endings.
