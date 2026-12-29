package plugin

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MuenYu/kioku/internal/library"
)

type fixture struct {
	*Host
	lib    *library.Library
	toasts []string
}

// newFixture returns a host over an empty library, with user plugins given as
// the permissions line of the manifest and the source, by ID.
func newFixture(t *testing.T, plugins map[string][2]string) *fixture {
	t.Helper()
	dir := t.TempDir()
	for id, p := range plugins {
		install(t, dir, id, p[0], p[1])
	}
	lib, err := library.Open(filepath.Join(t.TempDir(), "kioku.db"), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lib.Close() })
	f := &fixture{lib: lib}
	f.Host = NewHost(lib, dir, func(m string) { f.toasts = append(f.toasts, m) })
	return f
}

func install(t *testing.T, dir, id, permissions, source string) {
	t.Helper()
	folder := filepath.Join(dir, id)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"id": "` + id + `", "name": "` + id + `", "api": 1, "permissions": [` + permissions + `]}`
	for name, content := range map[string]string{"manifest.json": manifest, "main.js": source} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func (f *fixture) enable(t *testing.T, id string) *Plugin {
	t.Helper()
	if err := f.SetEnabled(id, true); err != nil {
		t.Fatal(err)
	}
	return f.find(id)
}

func TestBundledPluginsLoad(t *testing.T) {
	f := newFixture(t, nil)
	if len(f.Plugins()) != 3 {
		t.Fatalf("got %d bundled plugins", len(f.Plugins()))
	}
	for _, p := range f.Plugins() {
		if p.Enabled {
			t.Errorf("%s is on before the user turned it on", p.ID)
		}
		if f.enable(t, p.ID); p.Err != nil {
			t.Errorf("%s: %v", p.ID, p.Err)
		}
	}
}

func TestCloze(t *testing.T) {
	f := newFixture(t, nil)
	f.enable(t, "cloze")
	front, back := f.Render("{{Paris}} is in {{France}}", "Geography")
	if front != "**[ … ]** is in **[ … ]**" || back != "**Paris** is in **France**\n\nGeography" {
		t.Errorf("front %q, back %q", front, back)
	}
	if front, back := f.Render("plain", "card"); front != "plain" || back != "card" {
		t.Errorf("changed a card without blanks: %q, %q", front, back)
	}
}

func TestStarterDeck(t *testing.T) {
	f := newFixture(t, nil)
	f.enable(t, "starter-deck")
	if err := f.Run("starter-deck/create"); err != nil {
		t.Fatal(err)
	}
	decks, _ := f.lib.Decks()
	if len(decks) != 1 || decks[0].Total != 5 || len(f.toasts) != 1 {
		t.Errorf("decks %+v, toasts %q", decks, f.toasts)
	}
}

func TestSessionGoal(t *testing.T) {
	f := newFixture(t, nil)
	f.enable(t, "session-goal")
	for range 20 {
		f.Reviewed(library.Card{}, library.Good)
	}
	if len(f.toasts) != 2 {
		t.Errorf("toasts %q", f.toasts)
	}
}

func TestPermissionsAreEnforced(t *testing.T) {
	for name, source := range map[string]string{
		"render": `kioku.onRender(c => c)`,
		"review": `kioku.onReview(() => {})`,
		"decks":  `kioku.decks()`,
		"deck":   `kioku.addDeck("x")`,
		"card":   `kioku.addCard("x", "x", "x")`,
	} {
		f := newFixture(t, map[string][2]string{name: {"", source}})
		p := f.enable(t, name)
		if p.Err == nil || !strings.Contains(p.Err.Error(), "permission") || p.sandbox != nil {
			t.Errorf("%s ran without its permission: %v", name, p.Err)
		}
	}
}

func TestSandboxHasNoWayOut(t *testing.T) {
	f := newFixture(t, map[string][2]string{"nosy": {"", `
		for (const name of ["require", "process", "fetch", "XMLHttpRequest", "setTimeout"])
			if (typeof globalThis[name] !== "undefined") throw new Error(name + " is reachable");`}})
	if p := f.enable(t, "nosy"); p.Err != nil {
		t.Error(p.Err)
	}
}

func TestBrokenPluginDoesNotBreakCards(t *testing.T) {
	f := newFixture(t, map[string][2]string{
		"throws": {`"cards:read"`, `kioku.onRender(() => { throw new Error("oops") })`},
		"hangs":  {`"cards:read"`, `kioku.onRender(() => { while (true) {} })`},
	})
	throws, hangs := f.enable(t, "throws"), f.enable(t, "hangs")
	if front, back := f.Render("front", "back"); front != "front" || back != "back" {
		t.Errorf("rendered %q, %q", front, back)
	}
	if throws.Err == nil || !strings.Contains(throws.Err.Error(), "oops") {
		t.Errorf("throws: %v", throws.Err)
	}
	if !errors.Is(hangs.Err, errTimeout) || hangs.sandbox != nil {
		t.Errorf("a plugin that hangs was not stopped: %v", hangs.Err)
	}
}

func TestInvalidPluginsAreListedWithTheirError(t *testing.T) {
	f := newFixture(t, map[string][2]string{
		"cloze":  {"", ""}, // the ID of a bundled plugin
		"greedy": {`"files:write"`, ""},
	})
	broken := 0
	for _, p := range f.Plugins() {
		if p.Bundled {
			continue
		}
		broken++
		if p.Err == nil || f.SetEnabled(p.ID, true) == nil {
			t.Errorf("%s was accepted", p.Name)
		}
	}
	if broken != 2 {
		t.Errorf("listed %d broken plugins, want 2", broken)
	}
}

func TestEnabledIsRememberedUntilPermissionsChange(t *testing.T) {
	f := newFixture(t, map[string][2]string{"mine": {`"cards:read"`, `kioku.toast("hi")`}})
	f.enable(t, "mine")
	f.Reload()
	if !f.find("mine").Enabled {
		t.Error("forgot that the plugin was on")
	}
	install(t, f.Dir(), "mine", `"cards:read", "cards:write"`, `kioku.toast("more")`)
	f.Reload()
	if f.find("mine").Enabled {
		t.Error("an update got a new permission without asking")
	}
}
