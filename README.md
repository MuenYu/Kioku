# Kioku

Kioku (記憶, "memory") is a flashcard app that asks about each card just before you would forget it. It is a
modern take on Anki: calm to look at, quick to use, and open to plugins. It runs on macOS; other platforms come
later.

- **Study** with the [FSRS](https://github.com/open-spaced-repetition) scheduler, by mouse or keyboard
  (Space reveals, 1–4 rate).
- **Write** cards in Markdown, with a live preview.
- **Extend** it with small JavaScript [plugins](docs/plugins.md) that run in a sandbox.

It is written in Go alone, interface included, with [MyGo](https://mygo.run). AI agents write the code; a human
sets the direction.

## Run it

You need macOS 12 or later and [Go](https://go.dev/dl/) 1.27.

```sh
go tool mygo dev      # run, and restart on every change
go tool mygo build    # make build/darwin-arm64/Kioku.app and a disk image
```

Your cards are in `~/Library/Application Support/Kioku`. Set `KIOKU_DATA_DIR` to use another folder.

## Test it

```sh
scripts/check.sh                 # format, vet, unit and view tests
go test -tags e2e ./e2e          # drive the real app; screenshots go to artifacts/
```

## Find your way

| Path | What |
|---|---|
| `main.go` | Opens the library, the menu and the window |
| `internal/library` | The backend: decks, cards, reviews, scheduling, SQLite |
| `internal/plugin` | Finds, sandboxes and runs plugins; `bundled/` holds those that ship with Kioku |
| `internal/app` | The interface: `app.go` has the state and actions, the other files one view each |
| `e2e` | End-to-end tests that drive the built app from outside |

[docs/decisions.md](docs/decisions.md) says why it is built this way. Agents start with [AGENTS.md](AGENTS.md).
