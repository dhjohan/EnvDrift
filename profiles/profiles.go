package profiles

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
)

//go:embed manifest.json
var manifestJSON []byte

type Upstream struct {
	Repository string   `json:"repository"`
	Module     string   `json:"module"`
	Package    string   `json:"package"`
	Release    string   `json:"release"`
	Commit     string   `json:"commit"`
	API        []string `json:"api"`
	Options    string   `json:"options"`
}

type License struct {
	SPDX string `json:"spdx"`
	URL  string `json:"url"`
}

type Profile struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Upstream         Upstream `json:"upstream"`
	License          License  `json:"license"`
	KnownLimitations []string `json:"knownLimitations"`
}

type Manifest struct {
	SchemaVersion int       `json:"schemaVersion"`
	RecordedAt    string    `json:"recordedAt"`
	Profiles      []Profile `json:"profiles"`
}

var commitRE = regexp.MustCompile(`^[0-9a-f]{40}$`)

func ValidCommit(s string) bool { return commitRE.MatchString(s) }

func Load() (Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(manifestJSON, &m); err != nil {
		return Manifest{}, fmt.Errorf("profiles: embedded manifest is invalid: %w", err)
	}
	return m, nil
}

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
