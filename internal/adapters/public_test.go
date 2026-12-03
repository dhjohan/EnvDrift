package adapters

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dhjohan/EnvDrift/internal/adapters/compose"
	"github.com/dhjohan/EnvDrift/internal/adapters/dockercli"
	"github.com/dhjohan/EnvDrift/internal/adapters/nodedotenv"
	"github.com/dhjohan/EnvDrift/internal/adapters/pythondotenv"
	"github.com/dhjohan/EnvDrift/internal/core"
)

type publicRecord struct {
	Fixture  string                 `json:"fixture"`
	Profile  string                 `json:"profile"`
	Accepted bool                   `json:"accepted"`
	Values   map[string]goldenValue `json:"values"`
}

func TestAdaptersMatchPublicOSSFixtures(t *testing.T) {
	baseData, err := os.ReadFile(filepath.Join("..", "..", "fixtures", "base-env.json"))
	if err != nil {
		t.Fatal(err)
	}
	var baseEnv map[string]string
	if err := json.Unmarshal(baseData, &baseEnv); err != nil {
		t.Fatal(err)
	}
	registry := map[string]core.Profile{
		"docker-cli":    dockercli.New(),
		"compose":       compose.New(),
		"node-dotenv":   nodedotenv.New(),
		"python-dotenv": pythondotenv.New(),
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "oracle", "outcomes", "public.jsonl"))
	if err != nil {
		t.Fatalf("read public golden: %v", err)
	}
	checked := 0
	for _, line := range splitLines(data) {
		if len(line) == 0 {
			continue
		}
		var rec publicRecord
		if err := json.Unmarshal(line, &rec); err != nil {
			t.Fatalf("bad record: %v", err)
		}
		adapter := registry[rec.Profile]
		checked++
		t.Run(rec.Profile+"/"+rec.Fixture, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "fixtures", filepath.FromSlash(rec.Fixture)))
			if err != nil {
				t.Fatal(err)
			}
			got := adapter.Run(data, baseEnv)
			if got.Accepted != rec.Accepted {
				t.Fatalf("accepted = %v, oracle %v (diagnostic %q)", got.Accepted, rec.Accepted, got.Diagnostic)
			}
			if !rec.Accepted {
				return
			}
			if len(got.Values) != len(rec.Values) {
				t.Fatalf("key count = %d, oracle %d", len(got.Values), len(rec.Values))
			}
			for key, gv := range rec.Values {
				gv2, ok := got.Values[key]
				if !ok {
					t.Errorf("key %q missing", key)
					continue
				}
				if string(gv2.State) != gv.State {
					t.Errorf("key %q state = %q, oracle %q", key, gv2.State, gv.State)
				}
				if gv.State == "string" || gv.State == "empty" {
					want := ""
					if gv.Value != nil {
						want = *gv.Value
					}
					if strings.ToValidUTF8(gv2.Value, "�") != want {
						t.Errorf("key %q value = %q, oracle %q", key, gv2.Value, want)
					}
				}
			}
		})
	}
	entries, err := os.ReadDir(filepath.Join("..", "..", "fixtures", "public"))
	if err != nil {
		t.Fatal(err)
	}
	files := 0
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".env") {
			files++
		}
	}
	if want := 4 * files; checked != want {
		t.Fatalf("checked %d records, want %d (%d public fixtures x 4 profiles)", checked, want, files)
	}
}
