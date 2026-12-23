# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `channels.go`, `api/api.go`); versioned API routes under `api/v1/`.
- `handlers/` — Request handlers (`api/v1/<resource>`). Handlers call use cases.
- `responses/` — The JSON envelope; each domain's response shapes live in `responses/<domain>/`.
- `models/` — Database models (and `CurrentUser`).
- `usecases/<domain>/` — Business logic, registered in `usecases.New`, accessed via `usecases.From(ctx)`. One action per file with an `Execute` method; plain CRUD uses `usecases/crud`.
- `repositories/<domain>/` — Database queries, used only by use cases. Plain CRUD embeds `repositories/crud`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories. One seeder file per domain (`access.go`, `users.go`), listed in order in `seeders.go`.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- `make help` lists shortcuts
- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (handlers → usecases → repositories, no further abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

- Access control is role-based: `roles`, `permissions`, `role_has_permissions`, `user_has_roles` (a user may hold many roles). Permissions are named `"<object> <action>"` (e.g. `users read`). Guard a handler with `auth.Authorize(r, models.HasPermission("..."))`; the `super-admin` role passes every check. See `auth-and-authorization`.
- Repositories: one file per entity inside the domain package (`repositories/access/roles.go`, `permissions.go`), not one big file.
- Every new or changed API endpoint also gets a request in `postman/collections/COREHUB/V1/<Resource>/` (one `.request.yaml` per action; ids saved to environment variables by an `afterResponse` script).
- Postman workspace also holds `postman/specs/core-hub/index.yaml` (OpenAPI 3.1, the API contract), `postman/mocks/core-hub/` (generated from the spec with `postman mock generate postman/specs/core-hub/index.yaml -n "COREHUB Mock" -o postman/mocks/core-hub --port 4010 --force`; serves under `/api/v1/...`), and `postman/datasets/`. When an endpoint changes, update the spec, regenerate the mock, then `make postman-lint`. Flows, toolsets and documents have no local file format in the CLI, so they are not kept in the repo.
- Feature tests need a Postgres that may create databases. If `.env` points at a shared server that refuses, run a throwaway local instance and override `DATABASE_URL`; never point tests at a shared database.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
