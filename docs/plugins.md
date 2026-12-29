# Writing a plugin

A plugin is a folder with two files. Open the plugins folder from the Plugins page, add yours, press **Reload**, and
turn it on.

```
plugins/
└── shout/            the folder is named after the id
    ├── manifest.json
    └── main.js
```

```json
{
  "id": "shout",
  "name": "Shout",
  "version": "1.0.0",
  "description": "Shows cards in capitals.",
  "api": 1,
  "permissions": ["cards:read"]
}
```

```js
kioku.onRender(({ front, back }) => ({ front: front.toUpperCase(), back }));
```

`main.js` runs once, when the plugin starts, and registers what it does.

## API

| Call | What it does | Permission |
|---|---|---|
| `kioku.onRender(fn)` | `fn({front, back})` runs before a card shows. Return `{front, back}`, in Markdown, to change what shows, or nothing to leave it. The stored card does not change. | `cards:read` |
| `kioku.onReview(fn)` | `fn({card: {front, back}, rating})` runs after a card is rated `"Again"`, `"Hard"`, `"Good"` or `"Easy"`. | `cards:read` |
| `kioku.decks()` | Returns the decks: `[{id, name, total, due}]`. | `cards:read` |
| `kioku.addDeck(name)` | Creates a deck and returns it. | `cards:write` |
| `kioku.addCard(deckId, front, back)` | Adds a card to a deck. | `cards:write` |
| `kioku.addCommand({id, title, run})` | Adds a command to the palette (⌘K). | |
| `kioku.toast(message)` | Shows a short message. | |

Calls that fail throw an exception.

## Limits

- There are no files, network, timers or modules: only JavaScript itself and `kioku`.
- A hook has 100 ms and a command 2 s. A plugin that takes longer is stopped until it is reloaded.
- A plugin's latest error shows on the Plugins page. A card always shows, even if a plugin fails on it.
- An update that asks for other permissions is off until the user turns it on again.

The [bundled plugins](../internal/plugin/bundled) are small, complete examples.
