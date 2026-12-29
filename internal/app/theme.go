package app

import (
	"embed"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/MuenYu/kioku/internal/library"
)

// lightTheme is ink on warm paper with a matcha green accent; darkTheme is the
// same at night. Views use s.Palette, which follows whichever is on.
func lightTheme() *ui.Theme {
	t := *ui.LightTheme()
	t.Background = s.Hex("#fbfaf7")
	t.Surface = s.Hex("#ffffff")
	t.SurfaceHover = s.Hex("#f3f1eb")
	t.SurfacePressed = s.Hex("#eae7de")
	t.Border = s.Hex("#e6e2d8")
	t.Text = s.Hex("#25231f")
	t.TextMuted = s.Hex("#746f64")
	t.Radius = 8
	return t.WithAccent(s.Hex("#2f7d5b"))
}

func darkTheme() *ui.Theme {
	t := *ui.DarkTheme()
	t.Background = s.Hex("#191a18")
	t.Surface = s.Hex("#232522")
	t.SurfaceHover = s.Hex("#2c2f2b")
	t.SurfacePressed = s.Hex("#363a35")
	t.Border = s.Hex("#363a35")
	t.Text = s.Hex("#eceae4")
	t.TextMuted = s.Hex("#a09c91")
	t.Radius = 8
	return t.WithAccent(s.Hex("#5cb98d"))
}

var ratingColors = map[library.Rating]s.Color{
	library.Again: s.LightDark(s.Hex("#c2413b"), s.Hex("#f08a80")),
	library.Hard:  s.LightDark(s.Hex("#a96310"), s.Hex("#e5ad5c")),
	library.Good:  s.LightDark(s.Hex("#2f7d5b"), s.Hex("#6cc79b")),
	library.Easy:  s.LightDark(s.Hex("#2c6db0"), s.Hex("#7fb4ea")),
}

// Styles that several views share.
var (
	pageStyle = s.Of(s.Width(s.Fill), s.MaxWidth(820), s.Margin(0, s.AutoMargin), s.Padding(8, 40, 40, 40), s.Gap(24))
	title     = s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.LetterSpacing(-0.4))
	heading   = s.Of(s.FontSize(15), s.FontWeight(s.Semibold))
	muted     = s.TextColor(s.Palette.TextMuted)
	small     = s.Of(s.FontSize(12), muted)
	panel     = s.Of(
		s.Background(s.Palette.Surface), s.Radius(14), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.04)}),
	)
)

// iconFiles are from Lucide (https://lucide.dev), see icons/LICENSE.
//
//go:embed icons/*.svg
var iconFiles embed.FS

var (
	iconBack    = loadIcon("arrow-left")
	iconCheck   = loadIcon("check")
	iconCommand = loadIcon("command")
	iconDeck    = loadIcon("layers")
	iconDelete  = loadIcon("trash-2")
	iconEdit    = loadIcon("pencil")
	iconFolder  = loadIcon("folder-open")
	iconPlay    = loadIcon("play")
	iconPlugin  = loadIcon("puzzle")
	iconPlus    = loadIcon("plus")
	iconReload  = loadIcon("refresh-cw")
	iconToday   = loadIcon("sun")
)

func loadIcon(name string) *ui.SVG {
	data, err := iconFiles.ReadFile("icons/" + name + ".svg")
	if err != nil {
		panic(err) // the icons are embedded above
	}
	return ui.MustParseSVG(data)
}

// withIcon fills a button made with an empty label.
func withIcon(button ui.Element, icon *ui.SVG, label string) ui.Element {
	return button.Label(label).Children(func() {
		ui.Icon(icon)
		ui.Text(label).Style(s.NoWrap(true))
	})
}

// iconButton is a quiet button showing only an icon.
func iconButton(icon *ui.SVG, label string, onClick func()) ui.Element {
	return ui.Button("").Label(label).Tooltip(label).OnClick(onClick).
		Style(s.Background(s.Transparent), s.BorderWidth(0), s.Padding(6), muted,
			s.Hover(s.Background(s.Palette.SurfaceHover))).
		Children(func() { ui.Icon(icon) })
}
