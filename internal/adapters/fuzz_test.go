package adapters

import (
	"testing"

	"github.com/envdrift/envdrift/internal/adapters/compose"
	"github.com/envdrift/envdrift/internal/adapters/dockercli"
	"github.com/envdrift/envdrift/internal/adapters/nodedotenv"
	"github.com/envdrift/envdrift/internal/adapters/pythondotenv"
	"github.com/envdrift/envdrift/internal/core"
)

func FuzzAdaptersDeterministicAndPanicFree(f *testing.F) {
	seeds := [][]byte{
		[]byte("A=1\n"),
		[]byte("KEY=\"unterminated\nline2\n"),
		[]byte("export A=${VAR:-default}\r\n"),
		[]byte{0xef, 0xbb, 0xbf, 'A', '=', 1},
		[]byte("A=\xff\xfe\x00\x1b[31m\n"),
		[]byte("A=$(touch /tmp/pwned)\n"),
	}
	for _, s := range seeds {
		f.Add(s)
	}
	registry := map[string]core.Profile{
		"docker-cli":    dockercli.New(),
		"compose":       compose.New(),
		"node-dotenv":   nodedotenv.New(),
		"python-dotenv": pythondotenv.New(),
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		for id, adapter := range registry {
			r1 := adapter.Run(data, map[string]string{"VAR": "base-var"})
			r2 := adapter.Run(data, map[string]string{"VAR": "base-var"})
			if r1.Accepted != r2.Accepted {
				t.Fatalf("%s: acceptance not deterministic on %q", id, data)
			}
			if len(r1.Values) != len(r2.Values) {
				t.Fatalf("%s: key count not deterministic on %q", id, data)
			}
			for k, v1 := range r1.Values {
				v2, ok := r2.Values[k]
				if !ok || v1 != v2 {
					t.Fatalf("%s: value not deterministic for key %q on %q", id, k, data)
				}
			}
			if r1.Accepted && r1.Values == nil {
				t.Fatalf("%s: nil values on accepted parse", id)
			}
		}
	})
}
