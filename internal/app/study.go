package app

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/MuenYu/kioku/internal/library"
)

var ratingKeys = map[library.Rating]ui.Key{
	library.Again: ui.Key1, library.Hard: ui.Key2, library.Good: ui.Key3, library.Easy: ui.Key4,
}

const undoKey = ui.KeyU

// studyView is a study session: one card at a time over the whole window.
func (a *App) studyView() {
	ui.Shortcut(0, ui.KeyEscape, a.endStudy)
	ui.Shortcut(0, undoKey, func() {
		if !ui.Current().ShortcutRepeated() { // holding the key must not undo the whole session
			a.undoAnswer()
		}
	})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		a.studyBar()
		ui.DynamicOn(a.study.Get, func(step *studyCard) {
			switch {
			case step == nil: // the session is closing
			case step.done:
				a.studyDone(step)
			default:
				a.studyStep(step)
			}
		})
	})
}

// studyBar holds the way out, how far the session is and the way back.
func (a *App) studyBar() {
	bar := ui.Current().TitleBar()
	progress := func() float64 {
		step := a.study.Get()
		if step == nil {
			return 0
		}
		return float64(len(step.reviews)) / float64(max(1, len(step.reviews)+a.dueIn(step.deckID)))
	}
	ui.Row().DragWindow().Style(
		s.NoShrink(true), s.Gap(16), s.Height(52),
		s.Padding(func() s.Edges { return s.Pad(0, 24, 0, bar.Get().Left+20) }),
	).Children(func() {
		iconButton(iconBack, "End session", a.endStudy).Key("end-study")
		ui.ProgressBar(progress).Label("Session progress").Style(s.Grow(1), s.Height(6), s.Radius(3))
		ui.Text(func() string {
			if step := a.study.Get(); step != nil {
				return count(a.dueIn(step.deckID), "card") + " left"
			}
			return ""
		}).Style(small)
		ui.Show(a.canUndoAnswer, func() {
			// It outlives the step it acts on. Were it to take the focus when
			// clicked, the next Space would undo again, not show the answer.
			withIcon(ui.Button(""), iconUndo, "Undo rating").Key("undo-rating").KeepFocus().
				Tooltip(ui.ShortcutText(0, undoKey)).OnClick(a.undoAnswer)
		})
	})
}

var (
	appear = s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond}}),
		s.Enter(s.Opacity(0), s.Y(10)),
	)
	studyPanel = s.Of(panel, appear, s.Width(s.Fill), s.MaxWidth(640), s.MinHeight(300), s.Radius(20), s.Padding(36, 40),
		s.Gap(24), s.Justify(s.Center),
		s.Shadow(s.BoxShadow{Y: 12, Blur: 40, Color: s.RGBA(0, 0, 0, 0.07)}))
)

// studyText sets cards larger than the rest of the app.
var studyText = markdown.Options{Theme: &markdown.Theme{FontSize: 19}}

func (a *App) studyStep(step *studyCard) {
	reveal := func() { step.revealed.Set(true) }
	ui.Shortcut(0, ui.KeySpace, reveal)
	ui.Shortcut(0, ui.KeyEnter, reveal)
	for rating, key := range ratingKeys {
		ui.Shortcut(0, key, func() { a.answer(step, rating) })
	}

	ui.ScrollView().Style(s.Grow(1)).Children(func() {
		ui.Column().Style(s.MinHeight(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
			ui.Column().Style(studyPanel).Label("Card").Role(ui.RoleArticle).Children(func() {
				markdown.View(step.card.Front, &studyText)
				ui.Show(step.revealed, func() {
					ui.Column().Style(appear, s.Gap(24)).Children(func() {
						ui.Divider()
						markdown.View(step.card.Back, &studyText)
					})
				})
			})
		})
	})
	ui.Row().Style(s.NoShrink(true), s.Justify(s.Center), s.Gap(10), s.Padding(8, 24, 32, 24), s.Height(104)).Children(func() {
		ui.Show(step.revealed, func() {
			for _, rating := range library.Ratings {
				a.ratingButton(step, rating)
			}
		}, func() {
			ui.PrimaryButton("Show answer").Key("show-answer").Tooltip("Space").OnClick(reveal).
				Style(s.Padding(14, 40), s.Radius(12), s.FontSize(15))
		})
	})
}

func (a *App) ratingButton(step *studyCard, rating library.Rating) {
	color := ratingColors[rating]
	ui.Button("").Label(rating.String()+", "+step.intervals[rating]).Key("rate-"+rating.String()).
		Tooltip(ui.ShortcutText(0, ratingKeys[rating])).
		OnClick(func() { a.answer(step, rating) }).
		Style(s.Width(116), s.Direction(s.Vertical), s.Align(s.Center), s.Gap(2), s.Padding(10), s.Radius(12)).
		Children(func() {
			ui.Text(rating.String()).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(color))
			ui.Text(step.intervals[rating]).Style(small)
		})
}

// studyDone ends a session. Cards can become due while it shows, as time passes
// or a deletion is undone: then it offers to go on with the same session.
func (a *App) studyDone(step *studyCard) {
	due := func() int { return a.dueIn(step.deckID) }
	finished := "You finished " + count(len(step.reviews), "review") + ". "
	ui.Column().Style(appear, s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(24)).Children(func() {
		ui.Box().Style(s.Width(72), s.Height(72), s.Radius(36), s.Align(s.Center), s.Justify(s.Center), s.Background(bannerFill)).
			Children(func() {
				ui.Icon(iconCheck).Style(s.Width(32), s.Height(32), s.TextColor(s.Palette.Accent))
			})
		ui.Text("Well done").Style(title)
		ui.Text(func() string {
			if due() > 0 {
				return finished + "There is more to study now: " + count(due(), "card") + "."
			}
			return finished + "Come back when the next ones are due."
		}).Style(muted)
		button := s.Of(s.Margin(12, 0, 0, 0), s.Padding(10, 28))
		ui.Show(func() bool { return due() > 0 }, func() {
			ui.Row().Style(s.Gap(10)).Children(func() {
				ui.Button("Done").Key("finish-study").Style(button).OnClick(a.endStudy)
				ui.PrimaryButton("Keep studying").Key("keep-studying").Style(button).
					OnClick(func() { a.showNext(step.deckID, step.reviews) })
			})
		}, func() {
			ui.PrimaryButton("Done").Key("finish-study").Style(button).OnClick(a.endStudy)
		})
	})
}
