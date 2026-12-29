# Decisions

What was chosen, and why. To change one, change it here in the same pull request.

## One Go process, with a native interface

The interface is MyGo's native UI (Go, drawn on the GPU), not a web page. That keeps the project in one language,
makes the app small, and needs no cgo of our own. MyGo also builds for iOS, so an iPhone app can share the code.

The backend is a Go package in the same process, not a server: everything works offline and there is nothing to
deploy. `internal/library` does not depend on the interface.

MyGo is in beta and pinned in `go.mod`. Upgrade it in a pull request of its own.

## SQLite, in one file

MyGo's SQLite plugin comes prebuilt for every platform we aim at. IDs are UUIDv7 and times are Unix milliseconds, so
that collections from two devices could be merged one day. For the same reason deleting only marks a row, and
reviews are append-only: a card's schedule can always be computed again from them.

## Cards are Markdown, written as formatted text

The library stores Markdown, which outlives any editor. The fields show it as formatted text with MyGo's `richtext`,
so there is no preview. Reading and writing Markdown changes some of its notation, and leaves out what the editor
does not know, such as a `---` line. So a side is only written anew if its text was changed.

Tab goes to the next field, also in a list, where the editor alone would indent: ⌘] and ⌘[ do that.

## All interface text is in one file per language

The interface is in English and takes its text from `locales/en.json` with MyGo's i18n, so that a language can be added
without touching the code. Messages are whole sentences with placeholders: other languages order words differently, so
the code never joins pieces. Numbers have no thousands separators in English (`::group-off`); a translation may differ.

`internal/library` keeps its errors in English. The interface has messages for those the user causes, and shows any
other error as it is, below a title that is a message. The end-to-end tests spell out the English they expect instead
of reading it from the file, so that a wrong text fails.

## Undoing a rating adds a row

While a study session lasts, the user can undo its ratings, the latest first. The review stays, and a row in
`review_undos` says that it no longer counts, so a merge of two devices still only adds rows. Whatever reads the
reviews must leave out the undone ones. The schedule from before each rating is kept in memory only: that is why
undo ends with the session.

## FSRS-6 for scheduling

[go-fsrs](https://github.com/open-spaced-repetition/go-fsrs) v4, with its default parameters, is the maintained Go
version of FSRS. There is no Go version of FSRS-7 yet, and its optimizer, which would fit the parameters to the
user, is still in development. Because every review is kept, we can adopt both later without losing anything.

A card that is still being learned may show up to 20 minutes early, so that a session can be finished in one go.

## No plugins in the MVP

They will be designed separately, later. A working prototype, sandboxed JavaScript run by
[goja](https://github.com/dop251/goja), is kept at the tag `archive/plugins`.

It has a known flaw: `onRender` and `onReview` register the hook before they check the permission, so a plugin that
catches the exception still gets the cards. A future design must check first.

## Apple devices only

Kioku is for macOS now and for iOS later. Its user has only Apple devices, and sync will depend on iCloud, so Windows,
Linux and Android are not planned. That saves building, testing and maintaining what nobody would use.

## Local first; sync through iCloud later

The app always reads and writes its local SQLite file first, and works offline and without iCloud. Sync is not built
yet. It will exchange changes between devices through CloudKit, in the user's private database, so there is no server or
sign-in of our own to build, run and pay for. This replaces the plan for a sync server in Go on AWS.

- **Rows, not the file.** The database file never goes into iCloud Drive, which cannot merge two devices' changes and
  could damage a database in use.
- **Decks, cards, reviews and undos sync; schedules do not.** Each device computes a card's schedule again from its
  reviews, so that no review is lost when studying on two devices offline. How to settle two edits of the same card is
  still open.
- **Sync is not a backup:** a mistake reaches every device, and CloudKit leaves no folder to copy. See the next section.

What it costs: CloudKit needs a paid Apple Developer Program membership, which an iCloud+ subscription does not include.
It is reached from Swift, the one planned exception to Go alone, kept behind a Go interface. Apple's `CKSyncEngine`, the
likely way in, needs macOS 14 and iOS 17. Kioku supports macOS 13 until sync is built.

## No backup or export in the app

To keep a copy, the user quits Kioku and zips its data folder on the Mac, which holds everything. For one user that is
enough, and there is nothing to build or maintain. The risk is accepted: what changed since the last copy can be lost.

## For one user, without Anki data

Kioku is for one user. It does not import or export Anki data.

## What comes next

Later: global settings, including a daily limit of new cards, and a view for
restoring older deletions. Until then the app offers to undo each deletion, the latest first, until the user
dismisses the offer or quits.

## End-to-end tests drive the real binary

The tests in `e2e/` start the app as built and act on it through MyGo's automation socket, by the same tree that
screen readers use. CI runs them twice: in a real window, and headless. The socket exists only in builds with the
`e2e` tag.
