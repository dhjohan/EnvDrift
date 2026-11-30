package cli

import (
	"bytes"
	"strings"
	"testing"
)

func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestVersion(t *testing.T) {
	code, out, _ := run(t, "version")
	if code != ExitOK {
		t.Fatalf("exit = %d, want %d", code, ExitOK)
	}
	if !strings.Contains(out, "envdrift version") {
		t.Fatalf("stdout = %q, want a version line", out)
	}
}

func TestProfilesListsAllFourPinned(t *testing.T) {
	code, out, _ := run(t, "profiles")
	if code != ExitOK {
		t.Fatalf("exit = %d, want %d", code, ExitOK)
	}
	for _, id := range []string{"docker-cli", "compose", "node-dotenv", "python-dotenv"} {
		if !strings.Contains(out, id) {
			t.Errorf("profiles output missing %q:\n%s", id, out)
		}
	}
	for _, rel := range []string{"v29.10.1", "v2.17.0", "v18.0.10", "v1.2.4"} {
		if !strings.Contains(out, rel) {
			t.Errorf("profiles output missing release %q:\n%s", rel, out)
		}
	}
}

func TestCheckStubReportsIncomplete(t *testing.T) {
	code, _, stderr := run(t, "check", "fixture.env")
	if code != ExitIncomplete {
		t.Fatalf("exit = %d, want %d (incomplete analysis)", code, ExitIncomplete)
	}
	if !strings.Contains(stderr, "incomplete") {
		t.Fatalf("stderr = %q, want an incomplete-analysis diagnostic", stderr)
	}
}

func TestCheckUsageError(t *testing.T) {
	code, _, _ := run(t, "check")
	if code != ExitError {
		t.Fatalf("exit = %d, want %d", code, ExitError)
	}
}

func TestUnknownCommand(t *testing.T) {
	code, _, stderr := run(t, "frobnicate")
	if code != ExitError {
		t.Fatalf("exit = %d, want %d", code, ExitError)
	}
	if !strings.Contains(stderr, "unknown command") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestHelp(t *testing.T) {
	code, out, _ := run(t, "help")
	if code != ExitOK || !strings.Contains(out, "Usage:") {
		t.Fatalf("code = %d, out = %q", code, out)
	}
}

func TestNoArgs(t *testing.T) {
	code, _, stderr := run(t)
	if code != ExitError || !strings.Contains(stderr, "Usage:") {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
}
