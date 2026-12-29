package app

import (
	"strings"
	"time"

	"github.com/MuenYu/kioku/locales"
)

// duration holds the messages for how long until a card returns, one for each
// unit.
type duration struct {
	minutes, hours, days, months func(int) string
	years                        func(float64) string
}

var (
	// waitTime is the time alone, as "10m" or "4d".
	waitTime = duration{locales.WaitMinutes, locales.WaitHours, locales.WaitDays, locales.WaitMonths, locales.WaitYears}
	// cardDueIn says "in 10m" or "in 4d".
	cardDueIn = duration{locales.CardDueInMinutes, locales.CardDueInHours, locales.CardDueInDays, locales.CardDueInMonths, locales.CardDueInYears}
)

func (in duration) say(d time.Duration) string {
	const day = 24 * time.Hour
	switch {
	case d < time.Hour:
		return in.minutes(max(1, int(d.Round(time.Minute)/time.Minute)))
	case d < day:
		return in.hours(int(d.Round(time.Hour) / time.Hour))
	case d < 60*day:
		return in.days(int(d.Round(day) / day))
	case d < 365*day:
		return in.months(int(d / (30 * day)))
	}
	return in.years(d.Hours() / 24 / 365)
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
		return locales.TodayGreetingEvening()
	case h < 12:
		return locales.TodayGreetingMorning()
	case h < 18:
		return locales.TodayGreetingAfternoon()
	}
	return locales.TodayGreetingEvening()
}
