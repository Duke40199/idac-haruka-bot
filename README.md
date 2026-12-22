# idac-haruka-bot (Haruka)

A lean Discord **background-refresh worker** for Initial D The Arcade (IDAC),
structured on Clean / Hexagonal Architecture. It runs two scheduled Online Battle
(OB) data refreshers that crawl SEGA and post results to Discord channels, plus a
minimal command surface (`/status` and an owner-gated `/idac player-alias`).

Background workers (goroutines in `cmd/haruka/main.go`):
- **7.a — OB Car Meta sync** (`MetaSyncService`): crawls most-used OB cars and posts
  to `DISCORD_OB_META_CARS_CHANNEL_ID`.
- **7.b — OB Active Players sync** (`ActivePlayerSyncService`): crawls active OB
  players and posts to `DISCORD_OB_ACTIVE_PLAYERS_CHANNEL_ID`.

Both honor configurable downtime windows (`OB_*` env vars) and reach SEGA directly
over HTTP via the `sega_idac` client — no gRPC / `sega-idac-client` dependency.

> The full `/idac` slash-command surface (time-attack, rankings, OB meta, etc.) lives
> in [`idac-himawari-bot`](../idac-himawari-bot); Haruka focuses on the OB refreshers.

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
