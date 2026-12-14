# GoStream frontend

React + Vite. Run commands from `frontend/`.

```sh
npm install
npm run dev
```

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
