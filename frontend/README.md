# GoStream frontend

React + Vite. Run commands from `frontend/`.

```sh
npm install
npm run dev
```

## Authentication API

Use Docker Compose from the repository root for the full login flow at
http://localhost:3000. For Vite, run the Compose stack and use
`API_PROXY_TARGET=http://localhost:3000 npm run dev -- --port 3001`.
The registered callback and authenticated session page use port 3000.

React redirects the browser to GET /api/auth/login or GET /api/auth/register.
Keycloak collects credentials. Go handles GET /api/auth/callback and sets
an HttpOnly cookie. GET /api/v1/users/me returns the current profile or 401.
POST /api/auth/logout ends the GoStream session. Password recovery requires
additional Keycloak email configuration.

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
