# Agent guide

AI agents choose the technology, design, write, test, review and merge everything here. The human states what they
want and does not inspect pull requests before they merge, but may step in at any time. So the pull request must be
true and quick to read, and the code easy to step into.

Read [README.md](README.md) for the map and the commands, and [docs/decisions.md](docs/decisions.md) before
changing how something is built. For MyGo itself, run `go tool mygo skills`.

## Workflow

1. Branch from `main`. One pull request does one thing.
2. Decide technical questions yourself. Ask the human only when the answer changes what the product does, costs
   money, risks their data, or cannot be undone.
3. Run `scripts/check.sh` and `go test -tags e2e ./e2e`.
4. Fill in the pull request template with the evidence that verified the work: the user's action and the response it
   proves, what was run, on which commit, and its result. For anything visible, add the screenshots or GIF of those
   scenarios: `scripts/evidence-gifs.sh` makes the GIFs, and `gh pr create --attach` or `gh pr edit --attach` uploads
   them. Look at them first: a passing test does not show an ugly or broken layout.
5. The title is a [Conventional Commit](https://www.conventionalcommits.org): `feat(study): …`. Pull requests are
   squashed, so it becomes the commit on `main`.
6. Merge once all of these hold for the head commit: another agent reviewed it independently and found nothing
   blocking, the required checks (`check`, `e2e`, `build`, `title`) pass, the branch is up to date with `main`, and
   the evidence is in the pull request. A new commit needs another review.
7. Bring a branch up to date with `git rebase origin/main` and `git push --force-with-lease`; never merge `main` into
   it. The new head needs green checks and a review, like any new commit. Never force-push `main` or `evidence`, which
   keeps the images of older pull requests.

## Rules

- **CI proves the work.** Every feature has an end-to-end test in `e2e/`, built on a real scenario and the user's own
  actions. Never weaken or delete a test to get a green build.
- **Tests check intent, not logic:** when the user does this, do they get the right response? Name a test after what
  the user wants and assert what they can perceive, so that it survives a rewrite and fails when the behaviour breaks.
- **Protect the user's cards.** Migrations are only ever appended (`internal/library/schema.go`). Reviews are never
  changed or deleted. Deleting a card or a deck only marks its row, and the app offers Undo right after.
- **Keep the layers apart.** `library` knows nothing of windows. Only `schedule.go` knows the FSRS library.
- **No cgo and no macOS-only code** outside a file named `_darwin.go` with a fallback for the rest.
- **Time is a parameter.** The library takes a clock. Tests never sleep to let time pass.
- **Do not copy code from Anki**, which is AGPL.

## Style

Write for a person who opens the file once a year. Prefer a plain function to an abstraction with one use. Comments
say why, or what a reader cannot see; not what the next line does. Code, commits, documents and pull requests are in
English.
