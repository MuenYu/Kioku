# Agent guide

AI agents choose the technology, design, write and test everything here. The human states what they want, reads the
pull request, and rarely the code. So the pull request must be true and quick to read, and the code must be easy
to step into when they do.

Read [README.md](README.md) for the map and the commands, and [docs/decisions.md](docs/decisions.md) before
changing how something is built. For MyGo itself, run `go tool mygo skills`.

## Workflow

1. Branch from `main`. One pull request does one thing.
2. Decide technical questions yourself. Ask the human only when the answer changes what the product does, costs
   money, risks their data, or cannot be undone.
3. Run `scripts/check.sh` and `go test -tags e2e ./e2e`.
4. Fill in the pull request template. For anything visible, publish screenshots with `scripts/publish-evidence.sh`.
   Look at them first: a passing test does not show an ugly or broken layout.
5. The title is a [Conventional Commit](https://www.conventionalcommits.org): `feat(plugins): …`. Pull requests are
   squashed, so it becomes the commit on `main`.

## Rules

- **Every feature has an end-to-end test** in `e2e/` that uses it as a user would. Never weaken or delete a test to
  get a green build.
- **Protect the user's cards.** Migrations are only ever appended (`internal/library/schema.go`). Reviews are never
  changed or deleted. Deleting anything can be undone.
- **Keep the layers apart.** `library` knows nothing of plugins or windows, `plugin` nothing of windows. Only
  `schedule.go` knows the FSRS library.
- **No cgo and no macOS-only code** outside a file named `_darwin.go` with a fallback for the rest.
- **Time is a parameter.** The library takes a clock. Tests never sleep to let time pass.
- **The plugin API is a promise** to code we cannot see. Add to it freely; break it only by raising `apiVersion`.
- **Do not copy code from Anki**, which is AGPL.

## Style

Write for a person who opens the file once a year. Prefer a plain function to an abstraction with one use. Comments
say why, or what a reader cannot see; not what the next line does. Code, commits, documents and pull requests are in
English.
