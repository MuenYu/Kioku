# Decisions

What was chosen, and why. To change one, change it here in the same pull request.

## One Go process, with a native interface

The interface is MyGo's native UI (Go, drawn on the GPU), not a web page. That keeps the project in one language,
makes the app small, and needs no cgo, so the same code can be built for Windows, Linux, iOS and Android later.

The backend is a Go package in the same process, not a server: everything works offline and there is nothing to
deploy. `internal/library` does not depend on the interface, so a sync server can use it later.

MyGo is in beta and pinned in `go.mod`. Upgrade it in a pull request of its own.

## SQLite, in one file

MyGo's SQLite plugin comes prebuilt for every platform we aim at. IDs are UUIDv7 and times are Unix milliseconds, so
that collections from two devices could be merged one day. For the same reason deleting only marks a row, and
reviews are append-only: a card's schedule can always be computed again from them.

## FSRS-6 for scheduling

[go-fsrs](https://github.com/open-spaced-repetition/go-fsrs) v4, with its default parameters, is the maintained Go
version of FSRS. There is no Go version of FSRS-7 yet, and its optimizer, which would fit the parameters to the
user, is still in development. Because every review is kept, we can adopt both later without losing anything.

A card that is still being learned may show up to 20 minutes early, so that a session can be finished in one go.

## Plugins are sandboxed JavaScript

They run in [goja](https://github.com/dop251/goja), a JavaScript interpreter in pure Go.

- Go's own plugins do not work on Windows or iOS, and would have full access to the machine.
- WebAssembly would need a toolchain to write a ten-line plugin.
- goja needs no JIT, which iOS forbids, and a plugin is a text file that anyone can read.

A plugin reaches only the `kioku` object, within the permissions shown to the user, and is stopped if it hangs. Its
memory is not limited: goja cannot do that.

## End-to-end tests drive the real binary

The tests in `e2e/` start the app as built and act on it through MyGo's automation socket, by the same tree that
screen readers use. CI runs them twice: in a real window, and headless. The socket exists only in builds with the
`e2e` tag.
