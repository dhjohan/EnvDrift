// Package profiles exposes the pinned upstream profile manifest.
//
// The manifest (manifest.json) is the single source of truth for which
// upstream release, commit, API, options, and license each certified
// profile represents. It is embedded so the binary can report exact
// provenance at runtime.
package profiles

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
)

//go:embed manifest.json
var manifestJSON []byte

// Upstream describes the exact upstream implementation a profile certifies.
type Upstream struct {
	Repository string   `json:"repository"`
	Module     string   `json:"module"`
	Package    string   `json:"package"`
	Release    string   `json:"release"`
	Commit     string   `json:"commit"`
	API        []string `json:"api"`
	Options    string   `json:"options"`
}

// License records the upstream license and where the notice lives.
type License struct {
	SPDX string `json:"spdx"`
	URL  string `json:"url"`
}

// Profile is one certified reader profile.
type Profile struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Upstream         Upstream `json:"upstream"`
	License          License  `json:"license"`
	KnownLimitations []string `json:"knownLimitations"`
}

// Manifest is the parsed profile version manifest.
type Manifest struct {
	SchemaVersion int       `json:"schemaVersion"`
	RecordedAt    string    `json:"recordedAt"`
	Profiles      []Profile `json:"profiles"`
}

var commitRE = regexp.MustCompile(`^[0-9a-f]{40}$`)

// ValidCommit reports whether s is a full lowercase SHA-1 hex commit.
func ValidCommit(s string) bool { return commitRE.MatchString(s) }

// Load parses the embedded manifest.
func Load() (Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(manifestJSON, &m); err != nil {
		return Manifest{}, fmt.Errorf("profiles: embedded manifest is invalid: %w", err)
	}
	return m, nil
}

// IDs returns the certified profile IDs in manifest order.
func IDs() []string {
	m, err := Load()
	if err != nil {
		return nil
	}
	ids := make([]string, 0, len(m.Profiles))
	for _, p := range m.Profiles {
		ids = append(ids, p.ID)
	}
	return ids
}
