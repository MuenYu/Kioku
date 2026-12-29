package app

import (
	"fmt"
	"strings"
	"time"
)

// shortDuration writes how long until a card returns, as "10m" or "4d".
func shortDuration(d time.Duration) string {
	const day = 24 * time.Hour
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%dm", max(1, int(d.Round(time.Minute)/time.Minute)))
	case d < day:
		return fmt.Sprintf("%dh", int(d.Round(time.Hour)/time.Hour))
	case d < 60*day:
		return fmt.Sprintf("%dd", int(d.Round(day)/day))
	case d < 365*day:
		return fmt.Sprintf("%dmo", int(d/(30*day)))
	}
	return fmt.Sprintf("%.1fy", d.Hours()/24/365)
}

// count writes a number with its noun: "1 card", "2 cards".
func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// firstLine is a card's side as one line of plain text, for lists: what the
// user reads on the card, without the formatting.
func firstLine(markdown string) string {
	var b strings.Builder
	for _, paragraph := range readMarkdown(markdown).Paragraphs() {
		for _, run := range paragraph.Runs {
			if image := run.Attributes.Attachment; image != nil {
				b.WriteString(image.Name)
			} else {
				b.WriteString(run.Text)
			}
		}
		b.WriteByte(' ')
	}
	if line := strings.Join(strings.Fields(b.String()), " "); line != "" {
		return line
	}
	return markdown // such as a rule, which has no text but must not look like an empty card
}

func greeting(now time.Time) string {
	switch h := now.Hour(); {
	case h < 5:
		return "Good night"
	case h < 12:
		return "Good morning"
	case h < 18:
		return "Good afternoon"
	}
	return "Good evening"
}
