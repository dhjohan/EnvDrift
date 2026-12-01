package adapters

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/envdrift/envdrift/internal/adapters/compose"
	"github.com/envdrift/envdrift/internal/adapters/dockercli"
	"github.com/envdrift/envdrift/internal/adapters/nodedotenv"
	"github.com/envdrift/envdrift/internal/adapters/pythondotenv"
	"github.com/envdrift/envdrift/internal/core"
)

type goldenValue struct {
	State string  `json:"state"`
	Value *string `json:"value"`
}

type goldenRecord struct {
	Fixture  string                 `json:"fixture"`
	Profile  string                 `json:"profile"`
	Accepted bool                   `json:"accepted"`
	Values   map[string]goldenValue `json:"values"`
}

func loadGolden(t *testing.T) []goldenRecord {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "oracle", "outcomes", "golden.jsonl"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var records []goldenRecord
	for i, line := range splitLines(data) {
		if len(line) == 0 {
			continue
		}
		var r goldenRecord
		if err := json.Unmarshal(line, &r); err != nil {
			t.Fatalf("golden line %d: %v", i, err)
		}
		records = append(records, r)
	}
	return records
}

func splitLines(data []byte) [][]byte {
	var lines [][]byte
	start := 0
	for i, b := range data {
		if b == '\n' {
			lines = append(lines, data[start:i])
			start = i + 1
		}
	}
	if start < len(data) {
		lines = append(lines, data[start:])
	}
	return lines
}

func TestAdaptersMatchUpstreamOracle(t *testing.T) {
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
	records := loadGolden(t)
	checked := 0
	for _, rec := range records {
		adapter, ok := registry[rec.Profile]
		if !ok {
			continue
		}
		rec := rec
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
				t.Fatalf("key count = %d, oracle %d; got %v oracle %v", len(got.Values), len(rec.Values), keysOf(got.Values), keysOfGolden(rec.Values))
			}
			for key, gv := range rec.Values {
				gv2, ok := got.Values[key]
				if !ok {
					t.Errorf("key %q missing, oracle has it", key)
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
	if checked != 200 {
		t.Fatalf("checked %d records, want 200 (50 fixtures x 4 profiles)", checked)
	}
}

func keysOf(m map[string]core.Value) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func keysOfGolden(m map[string]goldenValue) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
