package compose

import (
	"strings"
	"testing"

	"github.com/envdrift/envdrift/internal/core"
)

var _ core.Profile = New()

func TestID(t *testing.T) {
	if got := New().ID(); got != "compose" {
		t.Fatalf("ID = %q, want %q", got, "compose")
	}
}

func TestRunBasicPairs(t *testing.T) {
	result := New().Run([]byte("A=1\nB=two\n"), nil)
	if !result.Accepted {
		t.Fatalf("accepted = false, diagnostic = %q", result.Diagnostic)
	}
	if result.Profile != "compose" {
		t.Fatalf("profile = %q", result.Profile)
	}
	if len(result.Values) != 2 {
		t.Fatalf("values = %v", result.Values)
	}
	if got := result.Values["A"]; got.State != core.StateString || got.Value != "1" {
		t.Fatalf("A = %+v", got)
	}
	if got := result.Values["B"]; got.State != core.StateString || got.Value != "two" {
		t.Fatalf("B = %+v", got)
	}
}

func TestRunInterpolatesBaseEnv(t *testing.T) {
	baseEnv := map[string]string{"VAR": "base-var"}
	result := New().Run([]byte("A=${VAR:-default}\n"), baseEnv)
	if !result.Accepted {
		t.Fatalf("accepted = false, diagnostic = %q", result.Diagnostic)
	}
	got := result.Values["A"]
	if got.State != core.StateString || got.Value != "base-var" {
		t.Fatalf("A = %+v, want string %q", got, "base-var")
	}
}

func TestRunInterpolatesDefaultWithoutBaseEnv(t *testing.T) {
	result := New().Run([]byte("A=${VAR:-default}\n"), map[string]string{})
	if !result.Accepted {
		t.Fatalf("accepted = false, diagnostic = %q", result.Diagnostic)
	}
	got := result.Values["A"]
	if got.State != core.StateString || got.Value != "default" {
		t.Fatalf("A = %+v, want string %q", got, "default")
	}
}

func TestRunAcceptsUTF8BOM(t *testing.T) {
	result := New().Run([]byte("\xef\xbb\xbfA=1\n"), nil)
	if !result.Accepted {
		t.Fatalf("accepted = false, diagnostic = %q", result.Diagnostic)
	}
	got := result.Values["A"]
	if got.State != core.StateString || got.Value != "1" {
		t.Fatalf("A = %+v", got)
	}
}

func TestRunEmptyValueIsEmptyState(t *testing.T) {
	result := New().Run([]byte("A=\n"), nil)
	if !result.Accepted {
		t.Fatalf("accepted = false, diagnostic = %q", result.Diagnostic)
	}
	got, ok := result.Values["A"]
	if !ok {
		t.Fatalf("values = %v", result.Values)
	}
	if got.State != core.StateEmpty {
		t.Fatalf("A = %+v, want empty state", got)
	}
	if got.Value != "" {
		t.Fatalf("A value = %q, want empty", got.Value)
	}
}

func TestRunUnterminatedQuoteRejected(t *testing.T) {
	result := New().Run([]byte("A=\"unterminated\n"), nil)
	if result.Accepted {
		t.Fatalf("accepted = true, want false")
	}
	if result.Profile != "compose" {
		t.Fatalf("profile = %q", result.Profile)
	}
	if result.Diagnostic == "" {
		t.Fatalf("diagnostic is empty")
	}
	if result.Values == nil {
		t.Fatalf("values is nil, want non-nil")
	}
	if len(result.Values) != 0 {
		t.Fatalf("values = %v, want empty", result.Values)
	}
}

func TestRunDiagnosticRedactsRawValues(t *testing.T) {
	result := New().Run([]byte("A=\"unterminated\n"), nil)
	if result.Accepted {
		t.Fatal("expected rejection")
	}
	if strings.Contains(result.Diagnostic, "\"unterminated") {
		t.Fatalf("diagnostic leaked raw value: %q", result.Diagnostic)
	}
	if !strings.Contains(result.Diagnostic, "<redacted>") {
		t.Fatalf("diagnostic should contain redaction marker: %q", result.Diagnostic)
	}
	quoted := New().Run([]byte("\"KEY\"=value\n"), nil)
	if strings.Contains(quoted.Diagnostic, "KEY") {
		t.Fatalf("diagnostic leaked quoted key: %q", quoted.Diagnostic)
	}
}

func TestRunPreservesValueExactly(t *testing.T) {
	result := New().Run([]byte("A=  spaced value  \n"), nil)
	if !result.Accepted {
		t.Fatalf("accepted = false, diagnostic = %q", result.Diagnostic)
	}
	got := result.Values["A"]
	if got.State != core.StateString || got.Value != "spaced value" {
		t.Fatalf("A = %+v", got)
	}
}
