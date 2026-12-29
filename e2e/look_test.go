//go:build e2e

package e2e

import (
	"bytes"
	"image/png"
	"testing"
)

// The tree that screen readers use tells what a text says, but not that it is
// bold. So these helpers look at the picture, as the user does.

// line is a line of text as it looks, in pixels.
type line struct {
	height int     // of its letters
	left   int     // where it starts
	ink    float64 // how much darker or lighter than the background it is, in all
}

// lines finds the lines of text inside an element. Something as faint as a border
// is none. The text cursor would count as text: move the focus away first.
func (k *kioku) lines(n node) []line {
	k.t.Helper()
	picture, err := png.Decode(bytes.NewReader(k.capture()))
	if err != nil {
		k.t.Fatal(err)
	}
	scale := float64(picture.Bounds().Dx()) / k.windowWidth()
	const inside = 4 // skips the border and the round corners
	left, right := int((n.Bounds.X+inside)*scale), int((n.Bounds.X+n.Bounds.Width-inside)*scale)
	top, bottom := int((n.Bounds.Y+inside)*scale), int((n.Bounds.Y+n.Bounds.Height-inside)*scale)
	light := func(x, y int) float64 {
		r, g, b, _ := picture.At(x, y).RGBA()
		return float64(r+g+b) / (3 * 0xffff)
	}
	background := light(left, top)

	var found []line
	inLine := false
	for y := top; y < bottom; y++ {
		first, ink := -1, 0.0
		for x := left; x < right; x++ {
			if d := max(light(x, y)-background, background-light(x, y)); d > 0.25 {
				ink += d
				if first < 0 {
					first = x
				}
			}
		}
		if first < 0 {
			inLine = false
			continue
		}
		if !inLine {
			found = append(found, line{left: first})
			inLine = true
		}
		l := &found[len(found)-1]
		l.height++
		l.ink += ink
		l.left = min(l.left, first)
	}
	return found
}

// wantFormatted fails unless four lines, which all say the same word, look like a
// heading, bold text, plain text and an item of a list.
func wantFormatted(t *testing.T, where string, lines []line) {
	t.Helper()
	if len(lines) != 4 {
		t.Fatalf("%s: got %d lines, want 4: %+v", where, len(lines), lines)
	}
	heading, bold, plain, item := lines[0], lines[1], lines[2], lines[3]
	if float64(heading.height) < 1.3*float64(plain.height) {
		t.Errorf("%s: the heading is not larger than plain text: %+v, %+v", where, heading, plain)
	}
	if bold.ink < 1.1*plain.ink || bold.height > plain.height+2 {
		t.Errorf("%s: the bold word is not bolder than the plain one: %+v, %+v", where, bold, plain)
	}
	if item.left < plain.left+3 || item.ink < plain.ink {
		t.Errorf("%s: the item has no bullet before it: %+v, %+v", where, item, plain)
	}
}
