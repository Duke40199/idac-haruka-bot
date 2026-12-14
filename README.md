# idac-haruka-bot (Haruka)

A minimal Discord bot scaffold for Initial D The Arcade (IDAC), structured on
Clean / Hexagonal Architecture. This is a reusable skeleton: it ships `/status`
and an owner-gated `/idac player-alias` command, with the wiring (config, Postgres,
Discord session, slash-command dispatch lifecycle, logger, tracer) in place to grow
new features.

> The full `/idac` command surface (time-attack, rankings, OB meta, etc.) now lives
> in [`idac-himawari-bot`](../idac-himawari-bot). Haruka is kept as a clean scaffold.

## Getting Started
```sh
cp .env.example .env   # fill in Discord token + DB creds
go mod tidy
go run ./cmd/haruka
```

## Project Structure
- Dependencies point inward: `adapter` → `domain/port` ← `domain/service`. The
  domain never imports an adapter; `cmd/haruka/main.go` is the composition root.
```
idac-haruka-bot/
├── .env.example                 # sample env (real .env is gitignored)
├── Dockerfile / .dockerignore
├── go.mod / go.sum
├── cmd/
│   └── haruka/
│       └── main.go              # entry point / dependency wiring
├── internal/
│   ├── adapter/                 # outward edges (DB, Discord)
│   │   ├── database/postgres.go
│   │   ├── discord/             # session, dispatch, handlers, router
│   │   └── repository/          # port.*Repository impls (Postgres)
│   ├── config/config.go         # env-driven config
│   └── domain/                  # core — no adapter imports
│       ├── entity/              # domain types
│       ├── port/                # interfaces (repository, …)
│       └── service/             # business logic
└── pkg/                         # shared helpers (logger, tracer, utils)
```
