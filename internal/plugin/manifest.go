package plugin

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
)

// apiVersion is the version of the JavaScript API that plugins are written
// for. Raise it only for a change that breaks existing plugins.
const apiVersion = 1

// Permission is something a plugin must declare before it can do it.
type Permission string

const (
	ReadCards  Permission = "cards:read"
	WriteCards Permission = "cards:write"
)

// Describe says what the permission allows, for the user who grants it.
func (p Permission) Describe() string {
	switch p {
	case ReadCards:
		return "Read cards"
	case WriteCards:
		return "Add cards"
	}
	return string(p)
}

// Manifest is a plugin's manifest.json.
type Manifest struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Version     string       `json:"version"`
	Description string       `json:"description"`
	API         int          `json:"api"`
	Permissions []Permission `json:"permissions"`
}

var validID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// readManifest reads the manifest of the plugin in the directory dir.
func readManifest(files fs.FS, dir string) (Manifest, error) {
	data, err := fs.ReadFile(files, dir+"/manifest.json")
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return Manifest{}, fmt.Errorf("manifest.json: %w", err)
	}
	switch {
	case !validID.MatchString(m.ID):
		return Manifest{}, fmt.Errorf("manifest.json: id %q must be lower-case words joined by hyphens", m.ID)
	case m.ID != dir:
		return Manifest{}, fmt.Errorf("manifest.json: id %q must match its folder %q", m.ID, dir)
	case m.Name == "":
		return Manifest{}, fmt.Errorf("manifest.json: name is missing")
	case m.API != apiVersion:
		return Manifest{}, fmt.Errorf("manifest.json: api is %d, this Kioku supports %d", m.API, apiVersion)
	}
	for _, p := range m.Permissions {
		if p != ReadCards && p != WriteCards {
			return Manifest{}, fmt.Errorf("manifest.json: unknown permission %q", p)
		}
	}
	slices.Sort(m.Permissions)
	return m, nil
}
