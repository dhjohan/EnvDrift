package compose

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	composedotenv "github.com/compose-spec/compose-go/v2/dotenv"
	"github.com/envdrift/envdrift/internal/core"
	"github.com/sirupsen/logrus"
)

func init() {
	logrus.SetOutput(io.Discard)
}

type Adapter struct{}

func New() Adapter {
	return Adapter{}
}

func (Adapter) ID() string {
	return "compose"
}

func (Adapter) Run(data []byte, baseEnv map[string]string) core.ProfileResult {
	lookup := func(key string) (string, bool) {
		value, ok := baseEnv[key]
		return value, ok
	}

	parsed, err := composedotenv.ParseWithLookup(bytes.NewReader(data), lookup)
	if err != nil {
		return core.ProfileResult{
			Profile:    "compose",
			Accepted:   false,
			Diagnostic: sanitizeDiagnostic(err.Error()),
			Values:     map[string]core.Value{},
		}
	}

	values := make(map[string]core.Value, len(parsed))
	for key, value := range parsed {
		if value == "" {
			values[key] = core.Value{State: core.StateEmpty}
			continue
		}
		values[key] = core.Value{State: core.StateString, Value: value}
	}

	return core.ProfileResult{
		Profile:  "compose",
		Accepted: true,
		Values:   values,
	}
}

func sanitizeDiagnostic(msg string) string {
	return escapeControlChars(redactQuotedSpans(msg))
}

func redactQuotedSpans(msg string) string {
	var b strings.Builder
	b.Grow(len(msg))
	inQuotes := false
	for i := 0; i < len(msg); i++ {
		c := msg[i]
		if c == '\\' && inQuotes && i+1 < len(msg) {
			i++
			continue
		}
		if c == '"' {
			if !inQuotes {
				b.WriteString("<redacted>")
				inQuotes = true
			} else {
				inQuotes = false
			}
			continue
		}
		if !inQuotes {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func escapeControlChars(msg string) string {
	var b strings.Builder
	b.Grow(len(msg))
	for _, r := range msg {
		switch {
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f):
			fmt.Fprintf(&b, `\x%02x`, r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
