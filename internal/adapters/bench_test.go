package adapters

import (
	"fmt"
	"strings"
	"testing"

	"github.com/envdrift/envdrift/internal/adapters/compose"
	"github.com/envdrift/envdrift/internal/adapters/dockercli"
	"github.com/envdrift/envdrift/internal/adapters/nodedotenv"
	"github.com/envdrift/envdrift/internal/adapters/pythondotenv"
	"github.com/envdrift/envdrift/internal/core"
)

func benchmarkInput(targetBytes int) []byte {
	var b strings.Builder
	for i := 0; b.Len() < targetBytes; i++ {
		fmt.Fprintf(&b, "KEY_%06d=value-%06d\n", i, i)
	}
	return []byte(b.String())
}

func benchmarkAdapters(b *testing.B, targetBytes int) {
	data := benchmarkInput(targetBytes)
	registry := map[string]core.Profile{
		"docker-cli":    dockercli.New(),
		"compose":       compose.New(),
		"node-dotenv":   nodedotenv.New(),
		"python-dotenv": pythondotenv.New(),
	}
	for id, adapter := range registry {
		b.Run(fmt.Sprintf("%s/%dKiB", id, targetBytes/1024), func(b *testing.B) {
			base := map[string]string{"VAR": "base-var"}
			for i := 0; i < b.N; i++ {
				res := adapter.Run(data, base)
				if !res.Accepted {
					b.Fatal("input should be accepted")
				}
			}
		})
	}
}

func BenchmarkAdapters10KiB(b *testing.B)   { benchmarkAdapters(b, 10*1024) }
func BenchmarkAdapters100KiB(b *testing.B)  { benchmarkAdapters(b, 100*1024) }
func BenchmarkAdapters1024KiB(b *testing.B) { benchmarkAdapters(b, 1024*1024) }
