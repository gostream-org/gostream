# GoStream frontend

React + Vite. Run commands from `frontend/`.

```sh
npm install
npm run dev
```

## Authentication API

The forms send JSON to the following endpoints on the frontend's origin. In development,
Vite forwards `/api/` to `http://127.0.0.1:8080` by default. To use another backend address,
set `API_PROXY_TARGET=http://127.0.0.1:9000` in `frontend/.env` and restart Vite.
In Docker Compose, Nginx forwards the same paths to `backend:8080`.

| Request                          | JSON body                                               | Expected success                                    |
| -------------------------------- | ------------------------------------------------------- | --------------------------------------------------- |
| `POST /api/auth/login`           | `{ "email": "…", "password": "…" }`                     | `204 No Content` and `Set-Cookie` for the session   |
| `POST /api/auth/register`        | `{ "displayName": "…", "email": "…", "password": "…" }` | `201 Created`                                       |
| `POST /api/auth/forgot-password` | `{ "email": "…" }`                                      | `202 Accepted` for both known and unknown addresses |

The frontend checks the status code and ignores response bodies. For login, the
backend should set a session cookie with `HttpOnly`, `SameSite=Lax`, `Path=/` and `Secure`
in HTTPS deployments. Registration returns the user to the existing sign-in flow via the
sign-in link. Login confirms success on the current page. Password recovery requests the
email link. A page for setting a new password from the link is outside the current flow.

The frontend shows specific messages for `401` on login, `409` on duplicate registration,
`422` on validation failures and `429` on rate limiting. Network errors and unexpected
statuses show an availability message. The backend must enforce validation, including a
nonempty display name of up to 80 characters and a password of at least 8 characters at
registration. The form checks the password confirmation locally.

## Code quality

- `npm run format` — format JavaScript, JSX, CSS, HTML and JSON with Prettier.
- `npm run format:check` — check formatting without changing files.
- `npm run lint` — check JavaScript and React rules with ESLint.
- `npm run lint:fix` — apply available ESLint fixes.
- `npm run test` — run authentication navigation and form tests (Vitest + Testing Library).
- `npm run test:watch` — rerun tests while editing.
- `npm run check` — check formatting, lint, tests and build.

Install the recommended VS Code extensions: Prettier and ESLint. Workspace settings
in `../.vscode/` enable formatting on save and point ESLint at this frontend.
Open either the repository root or `frontend/`; when opening only `frontend/`,
select Prettier as the default formatter and enable Format On Save in VS Code.

Prettier controls formatting; ESLint checks code quality. `eslint-config-prettier`
disables conflicting style rules. `.editorconfig` sets two-space indentation and LF endings.

Tests open `/login`, `/register` and `/forgot-password` directly. They do not depend on
the root route redirect, so a future home page can replace it freely. No backend is required.
