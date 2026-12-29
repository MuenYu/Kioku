package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// deckDialog names a new deck or renames one, while deckEditor holds a draft.
func (a *App) deckDialog() {
	ui.DialogFor(a.deckEditor, func(draft *deckDraft, dialog ui.Element) {
		name, action := "New deck", "Create"
		if draft.id != "" {
			name, action = "Rename deck", "Rename"
		}
		save := func() { a.saveDeck(draft) }
		dialog.Label(name).Style(s.Width(380), s.Padding(22), s.Gap(16), s.Radius(16))
		ui.Text(name).Style(heading)
		ui.TextInput(draft.name).Placeholder("Japanese").OnSubmit(save).Label("Deck name").Key("deck-name").Focus()
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			ui.Button("Cancel").OnClick(func() { a.deckEditor.Set(nil) })
			ui.PrimaryButton(action).Key("save-deck").Disabled(isBlank(draft.name)).OnClick(save)
		})
	})
}

func isBlank(text *ui.Signal[string]) func() bool {
	return func() bool { return strings.TrimSpace(text.Get()) == "" }
}
