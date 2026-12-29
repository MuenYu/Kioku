package library

import (
	"time"

	"github.com/open-spaced-repetition/go-fsrs/v4"
)

// Rating is how well the user remembered a card.
type Rating int

const (
	Again Rating = Rating(fsrs.Again)
	Hard  Rating = Rating(fsrs.Hard)
	Good  Rating = Rating(fsrs.Good)
	Easy  Rating = Rating(fsrs.Easy)
)

// Ratings lists every rating, from worst to best.
var Ratings = []Rating{Again, Hard, Good, Easy}

func (r Rating) String() string {
	switch r {
	case Again:
		return "Again"
	case Hard:
		return "Hard"
	case Good:
		return "Good"
	case Easy:
		return "Easy"
	}
	return "Unknown"
}

// State is where a card is in its life.
type State int

const (
	StateNew        State = State(fsrs.New)
	StateLearning   State = State(fsrs.Learning)
	StateReview     State = State(fsrs.Review)
	StateRelearning State = State(fsrs.Relearning)
)

// Schedule is when a card is due and what FSRS knows about the user's memory
// of it. This file is the only one that knows about the FSRS library.
type Schedule struct {
	Due            time.Time
	State          State
	Stability      float64
	Difficulty     float64
	ScheduledDays  int
	Reps           int
	Lapses         int
	RemainingSteps int
	LastReviewed   time.Time // zero until the first review
}

var scheduler = fsrs.NewFSRS(fsrs.DefaultParam())

func newSchedule(now time.Time) Schedule { return Schedule{Due: now, State: StateNew} }

// after returns the schedule once the card is rated at now.
func (s Schedule) after(rating Rating, now time.Time) (Schedule, error) {
	info, err := scheduler.Next(fsrs.Card{
		Due:            s.Due,
		Stability:      s.Stability,
		Difficulty:     s.Difficulty,
		ScheduledDays:  uint64(s.ScheduledDays),
		Reps:           uint64(s.Reps),
		Lapses:         uint64(s.Lapses),
		State:          fsrs.State(s.State),
		LastReview:     s.LastReviewed,
		RemainingSteps: s.RemainingSteps,
	}, now, fsrs.Rating(rating))
	if err != nil {
		return Schedule{}, err
	}
	c := info.Card
	return Schedule{
		Due:            c.Due,
		State:          State(c.State),
		Stability:      c.Stability,
		Difficulty:     c.Difficulty,
		ScheduledDays:  int(c.ScheduledDays),
		Reps:           int(c.Reps),
		Lapses:         int(c.Lapses),
		RemainingSteps: c.RemainingSteps,
		LastReviewed:   c.LastReview,
	}, nil
}
