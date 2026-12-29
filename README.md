# Kioku

Kioku (記憶, "memory") is a flashcard app that asks about each card just before you would forget it. It is a
modern take on Anki: calm to look at and quick to use.

- **Study** with the [FSRS](https://github.com/open-spaced-repetition) scheduler, by mouse or keyboard
  (Space reveals, 1–4 rate, U undoes a rating).
- **Write** cards in Markdown, which turns into formatted text as you type.

**Kioku is for Apple devices only.** It runs on macOS today, and an iPhone app is planned. Your cards will sync between
your devices through iCloud, which is why Windows, Linux and Android are not supported and not planned. Sync is not
built yet: for now, your cards stay on your Mac.

It is written in Go alone, interface included, with [MyGo](https://mygo.run). AI agents write the code; a human
sets the direction.

## Run it

You need macOS 13 or later and [Go](https://go.dev/dl/) 1.27.

```sh
go tool mygo dev      # run, and restart on every change
go tool mygo build    # make build/darwin-arm64/Kioku.app and a disk image
```

The built app keeps your cards in `~/Library/Application Support/Kioku`. `go tool mygo dev` runs a separate app with
cards of its own, in `Kioku Dev` beside it. To back cards up, quit the app and zip its folder. Set `KIOKU_DATA_DIR` to
use another folder.

## Test it

```sh
scripts/check.sh                 # format, vet, texts, unit and view tests
go test -tags e2e ./e2e          # drive the real app; screenshots go to artifacts/headless/
```

## Add a language

The texts of the interface are in `locales/en.json`, each with a description that says where it shows. Two stay in
English in every language: "Space", the name of the key, in a tooltip, and "Code, go", MyGo's name of a code block for
screen readers. To add a language:

1. Copy it to `locales/<tag>.json`, such as `zh-Hans.json` or `de.json`. Set `@@locale` to the tag, leave out the
   descriptions (the keys that start with a single `@`) and translate the rest. An LLM can do this from the file alone.
2. Run `go tool mygo generate`, which writes `locales/catalog_gen.go`. Commit both files.
3. Look at every page with `go tool mygo dev -lang <tag>`. A message that the file lacks shows in English;
   `go tool mygo i18n check` lists those. A few menu items that macOS adds stay in the language of the Mac here.

The app then follows the language of the Mac. MyGo brings its own texts, such as the Edit menu, in Japanese, Portuguese
(pt-PT) and Chinese. For another language, add them as `mygo.<key>`: see [MyGo's guide](https://mygo.run/docs/i18n).

## Find your way

| Path | What |
|---|---|
| `main.go` | Opens the library, the menu and the window |
| `internal/library` | The backend: decks, cards, reviews, scheduling, SQLite |
| `internal/app` | The interface: `app.go` has the state and actions, the other files one view each |
| `locales` | The texts of the interface, and the Go code generated from them |
| `e2e` | End-to-end tests that drive the built app from outside |

[docs/decisions.md](docs/decisions.md) says why it is built this way. Agents start with [AGENTS.md](AGENTS.md).

## License

[MIT](LICENSE). The icons in `internal/app/icons` are from Lucide and have [their own license](internal/app/icons/LICENSE).
