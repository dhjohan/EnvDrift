package profiles

import "testing"

func TestManifestShape(t *testing.T) {
	m, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if m.SchemaVersion != 1 {
		t.Errorf("schemaVersion = %d, want 1", m.SchemaVersion)
	}
	if m.RecordedAt == "" {
		t.Errorf("recordedAt must be recorded")
	}
	wantIDs := []string{"docker-cli", "compose", "node-dotenv", "python-dotenv"}
	if len(m.Profiles) != len(wantIDs) {
		t.Fatalf("got %d profiles, want %d", len(m.Profiles), len(wantIDs))
	}
	for i, want := range wantIDs {
		p := m.Profiles[i]
		if p.ID != want {
			t.Errorf("profile[%d].ID = %q, want %q", i, p.ID, want)
		}
		if p.Upstream.Release == "" {
			t.Errorf("%s: empty release", p.ID)
		}
		if !ValidCommit(p.Upstream.Commit) {
			t.Errorf("%s: commit %q is not a 40-char lowercase hex SHA", p.ID, p.Upstream.Commit)
		}
		if p.Name == "" {
			t.Errorf("%s: empty profile name", p.ID)
		}
		if p.Upstream.Repository == "" || p.Upstream.Package == "" {
			t.Errorf("%s: repository/package must be recorded", p.ID)
		}
		if p.Upstream.Module == "" {
			t.Errorf("%s: module must be recorded", p.ID)
		}
		if len(p.Upstream.API) == 0 {
			t.Errorf("%s: no API entries recorded", p.ID)
		}
		if p.License.SPDX == "" || p.License.URL == "" {
			t.Errorf("%s: license SPDX and URL must be recorded", p.ID)
		}
		if len(p.KnownLimitations) == 0 {
			t.Errorf("%s: no known limitations recorded", p.ID)
		}
	}
}

func TestIDs(t *testing.T) {
	ids := IDs()
	if len(ids) != 4 {
		t.Fatalf("IDs() = %v, want 4 certified profiles", ids)
	}
}
