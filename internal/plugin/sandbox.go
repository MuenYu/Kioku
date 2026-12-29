package plugin

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/dop251/goja"

	"github.com/MuenYu/kioku/internal/library"
)

const (
	hookLimit    = 100 * time.Millisecond // for a hook, which runs on every card
	commandLimit = 2 * time.Second        // for loading, or a command the user chose
	maxCallDepth = 1000
)

var errTimeout = errors.New("the plugin took too long and was stopped")

// sandbox is one plugin's JavaScript interpreter and what it registered.
type sandbox struct {
	vm       *goja.Runtime
	onRender []goja.Callable
	onReview []goja.Callable
	commands []command
}

type command struct {
	id, title string
	run       goja.Callable
}

// newSandbox runs a plugin's main.js, which registers its hooks and commands.
func newSandbox(p *Plugin, lib Library, toast func(string)) (*sandbox, error) {
	box := &sandbox{vm: goja.New()}
	box.vm.SetFieldNameMapper(goja.TagFieldNameMapper("json", true))
	box.vm.SetMaxCallStackSize(maxCallDepth)
	if err := box.vm.Set("kioku", box.api(p, lib, toast)); err != nil {
		return nil, err
	}
	err := box.limit(commandLimit, func() error {
		_, err := box.vm.RunScript(p.ID+"/main.js", p.source)
		return err
	})
	if err != nil {
		return nil, err
	}
	return box, nil
}

// limit runs JavaScript through fn and stops it after d.
func (b *sandbox) limit(d time.Duration, fn func() error) error {
	interrupted := make(chan struct{})
	timer := time.AfterFunc(d, func() {
		b.vm.Interrupt(errTimeout)
		close(interrupted)
	})
	err := fn()
	if !timer.Stop() {
		<-interrupted // or it could stop the next call instead
	}
	b.vm.ClearInterrupt()

	var stopped *goja.InterruptedError
	if errors.As(err, &stopped) {
		return errTimeout
	}
	return err
}

// The objects that plugins receive. Their JSON names are the plugin API, which
// docs/plugins.md describes.
type (
	jsSides struct {
		Front string `json:"front"`
		Back  string `json:"back"`
	}
	jsReview struct {
		Card   jsSides `json:"card"`
		Rating string  `json:"rating"`
	}
	jsDeck struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Total int    `json:"total"`
		Due   int    `json:"due"`
	}
	jsCommand struct {
		ID    string        `json:"id"`
		Title string        `json:"title"`
		Run   goja.Callable `json:"run"`
	}
)

// api builds the kioku object. An error that a function returns becomes a
// JavaScript exception.
func (b *sandbox) api(p *Plugin, lib Library, toast func(string)) map[string]any {
	need := func(permission Permission) error {
		if slices.Contains(p.Permissions, permission) {
			return nil
		}
		return fmt.Errorf("manifest.json does not ask for the permission %q", permission)
	}
	return map[string]any{
		"onRender": func(fn goja.Callable) error {
			b.onRender = append(b.onRender, fn)
			return need(ReadCards)
		},
		"onReview": func(fn goja.Callable) error {
			b.onReview = append(b.onReview, fn)
			return need(ReadCards)
		},
		"addCommand": func(c jsCommand) error {
			if c.ID == "" || c.Title == "" || c.Run == nil {
				return errors.New("a command needs an id, a title and a run function")
			}
			if slices.ContainsFunc(b.commands, func(other command) bool { return other.id == c.ID }) {
				return fmt.Errorf("there are two commands with the id %q", c.ID)
			}
			b.commands = append(b.commands, command{c.ID, c.Title, c.Run})
			return nil
		},
		"decks": func() ([]jsDeck, error) {
			if err := need(ReadCards); err != nil {
				return nil, err
			}
			decks, err := lib.Decks()
			out := make([]jsDeck, 0, len(decks))
			for _, d := range decks {
				out = append(out, jsDeck{d.ID, d.Name, d.Total, d.Due})
			}
			return out, err
		},
		"addDeck": func(name string) (jsDeck, error) {
			if err := need(WriteCards); err != nil {
				return jsDeck{}, err
			}
			d, err := lib.CreateDeck(name)
			return jsDeck{ID: d.ID, Name: d.Name}, err
		},
		"addCard": func(deckID, front, back string) error {
			if err := need(WriteCards); err != nil {
				return err
			}
			_, err := lib.AddCard(deckID, front, back)
			return err
		},
		"toast": toast,
	}
}

func (b *sandbox) render(front, back string) (string, string, error) {
	sides := jsSides{front, back}
	err := b.limit(hookLimit, func() error {
		for _, hook := range b.onRender {
			result, err := hook(goja.Undefined(), b.vm.ToValue(sides))
			if err != nil {
				return err
			}
			if goja.IsUndefined(result) || goja.IsNull(result) {
				continue // the hook leaves this card alone
			}
			if err := b.vm.ExportTo(result, &sides); err != nil {
				return fmt.Errorf("onRender must return {front, back}: %w", err)
			}
		}
		return nil
	})
	return sides.Front, sides.Back, err
}

func (b *sandbox) reviewed(card library.Card, rating library.Rating) error {
	event := jsReview{jsSides{card.Front, card.Back}, rating.String()}
	return b.limit(hookLimit, func() error {
		for _, hook := range b.onReview {
			if _, err := hook(goja.Undefined(), b.vm.ToValue(event)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (b *sandbox) runCommand(id string) error {
	for _, c := range b.commands {
		if c.id == id {
			return b.limit(commandLimit, func() error {
				_, err := c.run(goja.Undefined())
				return err
			})
		}
	}
	return fmt.Errorf("there is no command %q", id)
}
