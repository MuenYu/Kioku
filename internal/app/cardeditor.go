package app

import (
	"regexp"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/MuenYu/kioku/locales"
)

// cardDraft is the card being written (no id) or edited.
type cardDraft struct {
	id          string
	deckID      string
	front, back *side
	settled     bool // saved, or given up: it may close without a question
}

func (d *cardDraft) unsaved() bool { return !d.settled && (d.front.changed() || d.back.changed()) }

// side is one side of a card as it is written: formatted text, which is
// Markdown in the library.
type side struct {
	stored string // what the library has
	doc    *richtext.Document
}

// readMarkdown reads Markdown as a study session shows it: there, a new line
// within a paragraph is a space.
func readMarkdown(source string) richtext.Text {
	text := richtext.ParseMarkdown(source)
	for i, r := range []rune(text.String()) {
		if r == richtext.LineSeparator {
			text = text.ReplaceString(i, i+1, " ", text.AttributesAt(i))
		}
	}
	return text
}

func newSide(stored string) *side {
	return &side{stored, richtext.NewDocument(readMarkdown(stored))}
}

func (s *side) changed() bool {
	return markdownOf(s.doc.Text()) != markdownOf(readMarkdown(s.stored))
}

// markdown is what to store. The editor writes some Markdown in another way
// than the user did, and leaves some out: a side they did not change stays as
// it was.
func (s *side) markdown() string {
	if !s.changed() {
		return s.stored
	}
	return markdownOf(s.doc.Text())
}

// markdownOf returns nothing for a text without words, such as an empty list.
func markdownOf(text richtext.Text) string {
	if strings.TrimSpace(text.String()) == "" {
		return ""
	}
	return text.Markdown()
}

// cardDialog writes a new card or edits one, while cardEditor holds a draft.
// After a new card it stays open for the next one.
func (a *App) cardDialog() {
	// Escape and a click outside empty cardEditor. Putting the draft back keeps
	// the dialog as it is.
	ui.Watch(a.cardEditor.Get, func(draft, before *cardDraft) {
		if draft == nil && before != nil && before.unsaved() {
			a.cardEditor.Set(before)
			a.askDiscard.Set(true)
		}
	})
	ui.DialogFor(a.cardEditor, func(draft *cardDraft, dialog ui.Element) {
		name, action, closeLabel := locales.CardDialogEdit(), locales.CardDialogSave(), locales.CardDialogCancel()
		isNew := draft.id == ""
		if isNew {
			name, action, closeLabel = locales.CardDialogNew(), locales.CardDialogAdd(), locales.CardDialogDone()
		}
		var front, back, closing ui.Element
		save := func() {
			if !a.saveCard(draft) {
				return
			}
			if !isNew {
				a.dropCard()
				return
			}
			a.toast(locales.CardAdded())
			draft.front.doc.SetText(richtext.Text{})
			draft.back.doc.SetText(richtext.Text{})
			front.Focus()
		}
		dialog.Label(name).Style(s.Width(720), s.Padding(22), s.Gap(16), s.Radius(16))
		ui.Text(name).Style(heading)
		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Text(locales.CardDialogFront()).Style(small)
			front = cardField(draft.front, locales.CardDialogFront(), locales.CardDialogFrontHint(), &closing, &back).Key("card-front")
			front.Focus()
			ui.Text(locales.CardDialogBack()).Style(small, s.Margin(8, 0, 0, 0))
			back = cardField(draft.back, locales.CardDialogBack(), locales.CardDialogBackHint(), &front, &closing).Key("card-back")
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Text(locales.CardDialogHelp(ui.ShortcutText(ui.Cmd, ui.KeyBracketRight), ui.ShortcutText(ui.Cmd, ui.KeyEnter))).
				Style(small, s.Grow(1), s.Basis(0))
			closing = ui.Button(closeLabel).Key("close-card").OnClick(a.closeCard)
			ui.PrimaryButton(action).Key("save-card").OnClick(save).
				Disabled(func() bool { return draft.front.markdown() == "" })
		})
		ui.Shortcut(ui.Cmd, ui.KeyEnter, save)
	})
	ui.AlertDialog(a.askDiscard, locales.DiscardTitle(), locales.DiscardText(),
		ui.AlertButton{Label: locales.DiscardConfirm(), Destructive: true, OnClick: a.dropCard},
		ui.AlertButton{Label: locales.DiscardKeepEditing()})
}

// cardField edits a side as formatted text. Tab always goes on to the next
// field, as in any form: the editor alone would indent in a list, and leave no
// way out with the keyboard.
func cardField(side *side, label, placeholder string, previous, next *ui.Element) ui.Element {
	c := ui.Current()
	// Both fields and the rest of the dialog, 240 high, must fit the smallest window.
	height := func() float32 { return min(210, (c.Size().Get().Height-240)/2) }
	return richtext.Editor(side.doc, richtext.EditorOptions{
		Label: label, Placeholder: placeholder, LineHeight: 1.5, Theme: fieldTheme,
		OnKey: func(key ui.Key, mods ui.Modifiers) bool {
			switch {
			case key == ui.KeyTab && mods == 0:
				next.Focus()
			case key == ui.KeyTab && mods == ui.Shift:
				previous.Focus()
			case key == ui.KeyV && mods == ui.Cmd:
				return pasteMarkdown(c, side.doc)
			default:
				// Markdown cannot align text, so it would be lost.
				return mods == ui.Shift|ui.Cmd &&
					(key == ui.KeyBracketLeft || key == ui.KeyBracketRight || key == ui.KeyBackslash)
			}
			return true
		},
		OnCommand: func(name string) bool { return name == "paste" && pasteMarkdown(c, side.doc) },
		Menu:      func(m *ui.Menu) { m.EditItems() }, // unlike the editor's own, asks OnCommand
	}).Style(s.Height(height), s.Radius(8))
}

// pasteMarkdown formats Markdown that was copied as plain text, and tells
// whether it did. The editor pastes the rest: formats of other apps, and text
// without any marks.
func pasteMarkdown(c *ui.Context, doc *richtext.Document) bool {
	rich := []transfer.Format{richtext.Format, transfer.HTML, richtext.RTF, transfer.Markdown}
	for _, format := range c.Clipboard().Formats() {
		if slices.Contains(rich, format) {
			return false
		}
	}
	if at := doc.Formatting().Paragraph; at.CodeBlock || at.Row != richtext.NoRow {
		return false
	}
	copied := c.Clipboard().Text()
	text := readMarkdown(copied)
	if !isFormatted(copied, text) {
		return false // the editor keeps its lines
	}
	doc.Edit(func(e *richtext.Edit) { pasteInto(e, text) })
	return true
}

// pasteInto puts text in place of the selection. A block at its start or its
// end, such as code, gets a paragraph of its own: joined to the words around it,
// it would lose its style, or they theirs. A plain paragraph there joins them, and
// takes the style of their paragraph.
func pasteInto(e *richtext.Edit, text richtext.Text) {
	var plain richtext.ParagraphStyle
	first, last := text.ParagraphStyleAt(0), text.ParagraphStyleAt(text.Len())
	anchor, caret := e.Selection()
	start, end := min(anchor, caret), max(anchor, caret)
	before, after := e.Text().ParagraphStyleAt(start), e.Text().ParagraphStyleAt(end)
	_, to := e.Text().ParagraphRange(end)
	if last == plain && end < to {
		last = after
	} else if end < to {
		e.ReplaceString(end, end, "\n", richtext.Attributes{})
	}
	if from, _ := e.Text().ParagraphRange(start); first != plain && from < start {
		e.ReplaceString(start, start, "\n", richtext.Attributes{})
		start, end = start+1, end+1
	}
	e.Replace(start, end, text)
	end = start + text.Len()
	// Joined paragraphs have the style of their first letter, and an empty last
	// line that of where it was put.
	e.FormatParagraphs(end, end, func(p *richtext.ParagraphStyle) { *p = last })
	if first == plain {
		e.FormatParagraphs(start, start, func(p *richtext.ParagraphStyle) { *p = before })
	}
	e.Select(end, end)
}

// indentedBelowText finds a line that is indented right below one that is not.
// To Markdown it goes on with that line, so its indentation means nothing.
var indentedBelowText = regexp.MustCompile(`(?m)^\S.*\n( {4}|\t)`)

// isFormatted tells whether reading source as Markdown, which gave text, found
// any formatting.
func isFormatted(source string, text richtext.Text) bool {
	if !slices.Equal(strings.Fields(text.String()), strings.Fields(source)) {
		return true // the marks are gone
	}
	// Only code can be marked by nothing but its indentation. Program text that
	// was not written as Markdown is indented too, and would lose its lines.
	for _, paragraph := range text.Paragraphs() {
		if paragraph.Style.CodeBlock {
			return !indentedBelowText.MatchString(source)
		}
	}
	return false
}

// fieldTheme gives a field the proportions of the card in a study session. Its
// colors follow the window's theme.
var fieldTheme = func() *richtext.Theme {
	study := markdown.DefaultTheme(ui.LightTheme())
	theme := &richtext.Theme{ParagraphSpacing: study.BlockSpacing, Indent: study.ListIndent}
	for i, h := range study.Headings {
		theme.Headings[i] = richtext.HeadingStyle{Size: h.Size, Weight: int(h.Weight), Color: h.Color}
	}
	return theme
}()
