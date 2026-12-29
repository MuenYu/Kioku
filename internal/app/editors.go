package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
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

// cardDialog writes a new card or edits one, while cardEditor holds a draft.
// After a new card it stays open for the next one.
func (a *App) cardDialog() {
	ui.DialogFor(a.cardEditor, func(draft *cardDraft, dialog ui.Element) {
		name, action, isNew := "Edit card", "Save", draft.id == ""
		if isNew {
			name, action = "New card", "Add card"
		}
		var front ui.Element
		save := func() {
			if !a.saveCard(draft) {
				return
			}
			if !isNew {
				a.cardEditor.Set(nil)
				return
			}
			a.toast("Card added")
			draft.front.Set("")
			draft.back.Set("")
			front.Focus()
		}
		dialog.Label(name).Style(s.Width(720), s.Padding(22), s.Gap(16), s.Radius(16))
		ui.Text(name).Style(heading)
		ui.Row().Style(s.Gap(18), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(6)).Children(func() {
				ui.Text("Front").Style(small)
				front = ui.TextArea(draft.front).Placeholder("What to ask").Lines(4, 8).OnSubmit(save).
					Label("Front").Key("card-front")
				front.Focus()
				ui.Text("Back").Style(small, s.Margin(8, 0, 0, 0))
				ui.TextArea(draft.back).Placeholder("The answer").Lines(4, 8).OnSubmit(save).
					Label("Back").Key("card-back")
			})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(6)).Children(func() {
				ui.Text("Preview").Style(small)
				a.cardPreview(draft)
			})
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Text("Markdown works on both sides. "+ui.ShortcutText(ui.Cmd, ui.KeyEnter)+" saves.").Style(small, s.Grow(1))
			ui.Button(map[bool]string{true: "Done", false: "Cancel"}[isNew]).Key("close-card").
				OnClick(func() { a.cardEditor.Set(nil) })
			ui.PrimaryButton(action).Key("save-card").Disabled(isBlank(draft.front)).OnClick(save)
		})
		ui.Shortcut(ui.Cmd, ui.KeyEnter, save)
	})
}

// cardPreview shows the draft as a study session will, plugins included.
func (a *App) cardPreview(draft *cardDraft) {
	type sides struct{ front, back string }
	rendered := ui.NewMemo(func() sides {
		front, back := a.plugins.Render(draft.front.Get(), draft.back.Get())
		return sides{front, back}
	})
	ui.ScrollView().Style(panel, s.Background(s.Palette.Background), s.Grow(1), s.Basis(0), s.Padding(16), s.Gap(12)).
		Children(func() {
			markdown.View(func() string { return rendered.Get().front }, nil)
			ui.Divider()
			markdown.View(func() string { return rendered.Get().back }, nil)
		})
}

func isBlank(text *ui.Signal[string]) func() bool {
	return func() bool { return firstLine(text.Get()) == "" }
}
