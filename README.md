# CombatKeys

A multiplayer typing-race site: solo typing tests plus real-time races against other people.

[![CI](https://github.com/cvrlp/combatkeys/actions/workflows/ci.yml/badge.svg)](https://github.com/cvrlp/combatkeys/actions/workflows/ci.yml)

## Stack

- **Web:** Next.js (React) and Tailwind, in `apps/web`.
- **Typing engine:** a TypeScript package in `packages/engine` and a Go port in `backend/internal/engine`, kept in step by the shared test cases in `spec/conformance`.
- **API:** Go, with the contract written first in `backend/api/openapi.yaml`.
- **Real-time races:** Go WebSockets, with Protobuf messages defined in `proto/`.
- **Database:** PostgreSQL, with goose migrations and sqlc queries.

## Local development

### Prerequisites

- [Docker](https://www.docker.com/products/docker-desktop/)
- [Go](https://go.dev/dl/)
- [Node](https://nodejs.org/) and [pnpm](https://pnpm.io/installation)
- [Task](https://taskfile.dev)

### First run

```sh
pnpm install
cp .env.example .env
task db:up
task db:migrate
task db:seed
task dev
```

Open http://localhost:3000. Use `localhost`, not `127.0.0.1`, so the browser sends the guest cookie that the API on `localhost:8080` sets.

### Everyday commands

| Command | What it does |
| --- | --- |
| `task dev` | Runs the API on port 8080 and the web app on port 3000. Account emails show up at http://localhost:8025. |
| `task test` | Runs the TypeScript and Go tests. The Go tests start their own Postgres with testcontainers. |
| `task e2e` | Brings the database up to date, then runs the Playwright tests against the API, the web app and Postgres. It reuses `task dev` if that's running. |
| `task generate` | Regenerates the code built from the SQL queries, the OpenAPI contract and the race protocol |
| `task admin` | Lists the owner's commands, such as `task admin -- ban NAME` and `task admin -- recent 50` |
| `task db:down` | Stops Postgres. The data stays in a Docker volume. |
