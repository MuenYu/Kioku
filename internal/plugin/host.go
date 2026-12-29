// Package plugin finds, runs and sandboxes Kioku's plugins.
//
// A plugin is a folder with a manifest.json and a main.js. Its JavaScript runs
// in an interpreter of its own that has no files, no network and no timers:
// all it can reach is the kioku object that sandbox.go defines, within the
// permissions the user agreed to.
package plugin

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/MuenYu/kioku/internal/library"
)

//go:embed bundled
var bundledFiles embed.FS

// Library is the part of the backend that plugins act on.
type Library interface {
	Decks() ([]library.Deck, error)
	CreateDeck(name string) (library.Deck, error)
	AddCard(deckID, front, back string) (library.Card, error)
	Setting(key string) (string, error)
	SetSetting(key, value string) error
}

// Plugin is an installed plugin, on or off.
type Plugin struct {
	Manifest
	Bundled bool  // ships with Kioku
	Enabled bool  // the user turned it on
	Err     error // why it could not load, or its latest failure

	source  string
	sandbox *sandbox // nil unless it is running
}

// CanEnable tells whether the plugin loaded well enough to be turned on.
func (p *Plugin) CanEnable() bool { return p.source != "" }

// Command is an action that a plugin offers.
type Command struct {
	ID    string // unique among all plugins
	Title string
	By    string // the plugin's name
}

// Host holds the installed plugins. Use it from one goroutine.
type Host struct {
	lib     Library
	dir     string
	toast   func(message string)
	plugins []*Plugin
}

// NewHost returns a host of the bundled plugins and those in the folder dir,
// which need not exist. toast shows a short message to the user.
func NewHost(lib Library, dir string, toast func(string)) *Host {
	h := &Host{lib: lib, dir: dir, toast: toast}
	h.Reload()
	return h
}

// Dir is the folder where the user installs plugins.
func (h *Host) Dir() string { return h.dir }

// Plugins lists the installed plugins, bundled ones first.
func (h *Host) Plugins() []*Plugin { return slices.Clone(h.plugins) }

// Reload reads every plugin from disk again and starts the enabled ones.
func (h *Host) Reload() {
	h.plugins = nil
	bundled, err := fs.Sub(bundledFiles, "bundled")
	if err != nil {
		panic(err) // the folder is embedded above
	}
	h.load(bundled, true)
	h.load(os.DirFS(h.dir), false)
}

func (h *Host) load(files fs.FS, bundled bool) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return // no plugins folder yet
	}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		p := &Plugin{Bundled: bundled}
		p.Manifest, p.Err = readManifest(files, entry.Name())
		if p.Err == nil && h.find(p.ID) != nil {
			p.Err = fmt.Errorf("another plugin already has the id %q", p.ID)
		}
		if p.Err == nil {
			var source []byte
			source, p.Err = fs.ReadFile(files, entry.Name()+"/main.js")
			p.source = string(source)
		}
		if p.Err != nil {
			// It is listed only to say what is wrong. Its ID must not be
			// one that can be enabled.
			p.Manifest = Manifest{ID: "broken/" + entry.Name(), Name: entry.Name()}
		} else if h.granted(p) {
			h.start(p)
		}
		h.plugins = append(h.plugins, p)
	}
}

func (h *Host) find(id string) *Plugin {
	for _, p := range h.plugins {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// SetEnabled turns a plugin on or off and remembers it.
func (h *Host) SetEnabled(id string, on bool) error {
	p := h.find(id)
	if p == nil || !p.CanEnable() {
		return fmt.Errorf("plugin %q cannot be enabled", id)
	}
	value := ""
	if on {
		value = grant(p)
	}
	if err := h.lib.SetSetting(settingKey(id), value); err != nil {
		return err
	}
	if on {
		h.start(p)
	} else {
		p.Enabled, p.sandbox, p.Err = false, nil, nil
	}
	return nil
}

func settingKey(id string) string { return "plugin." + id }

// grant is what is stored for an enabled plugin: the permissions the user saw.
// An update that asks for others no longer matches, and stays off until the
// user turns it on again.
func grant(p *Plugin) string { return fmt.Sprintf("on %v", p.Permissions) }

func (h *Host) granted(p *Plugin) bool {
	value, err := h.lib.Setting(settingKey(p.ID))
	return err == nil && value == grant(p)
}

func (h *Host) start(p *Plugin) {
	p.Enabled = true
	p.sandbox, p.Err = newSandbox(p, h.lib, h.toast)
}

// failed records a plugin's failure. A plugin that hangs is stopped, so that it
// cannot slow down every card.
func (p *Plugin) failed(err error) {
	p.Err = err
	if errors.Is(err, errTimeout) {
		p.sandbox = nil
	}
}

// Render passes the two sides of a card through every running plugin. A plugin
// that fails is skipped, so the user always sees a card.
func (h *Host) Render(front, back string) (string, string) {
	for _, p := range h.plugins {
		if p.sandbox == nil {
			continue
		}
		f, b, err := p.sandbox.render(front, back)
		if err != nil {
			p.failed(err)
			continue
		}
		front, back = f, b
	}
	return front, back
}

// Reviewed tells every running plugin that a card was rated.
func (h *Host) Reviewed(card library.Card, rating library.Rating) {
	for _, p := range h.plugins {
		if p.sandbox == nil {
			continue
		}
		if err := p.sandbox.reviewed(card, rating); err != nil {
			p.failed(err)
		}
	}
}

// Commands lists the commands of the running plugins.
func (h *Host) Commands() []Command {
	var out []Command
	for _, p := range h.plugins {
		if p.sandbox == nil {
			continue
		}
		for _, c := range p.sandbox.commands {
			out = append(out, Command{ID: p.ID + "/" + c.id, Title: c.title, By: p.Name})
		}
	}
	return out
}

// Run runs a command by its ID.
func (h *Host) Run(commandID string) error {
	pluginID, name, _ := strings.Cut(commandID, "/")
	p := h.find(pluginID)
	if p == nil || p.sandbox == nil {
		return fmt.Errorf("plugin %q is not running", pluginID)
	}
	err := p.sandbox.runCommand(name)
	if err != nil {
		p.failed(err)
	}
	return err
}
