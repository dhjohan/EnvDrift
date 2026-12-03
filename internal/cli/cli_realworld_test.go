package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dhjohan/EnvDrift/internal/core"
)

var realWorldSecrets = []string{
	"r3al-l00king-synth3tic",
	"p@ssw0rd-synth3tic",
	"base-key-r3al-l00king-synth3tic",
	"db.internal",
	"1.4.2",
	"café",
	"line2",
	"line3",
}

func TestRealWorldScenariosReportDocumentedDrift(t *testing.T) {
	base := filepath.Join("..", "..", "fixtures", "realworld", "base-env.json")
	cases := []struct {
		file     string
		exitCode int
		want     []string
	}{
		{"01-compose-export.env", ExitDrift, []string{
			core.RuleParseAcceptanceDrift,
			core.RuleValueDrift,
		}},
		{"02-ci-interpolation.env", ExitDrift, []string{core.RuleValueDrift}},
		{"03-node-app.env", ExitDrift, []string{
			core.RuleKeyPresenceDrift,
			core.RuleValueDrift,
		}},
		{"04-multiline-unicode.env", ExitDrift, []string{
			core.RuleParseAcceptanceDrift,
			core.RuleValueDrift,
		}},
		{"05-shell-payload.env", ExitDrift, []string{core.RuleValueDrift}},
	}
	for _, c := range cases {
		path := filepath.Join("..", "..", "fixtures", "realworld", c.file)
		t.Run(c.file, func(t *testing.T) {
			code, out, errOut := run(t, "check", path, "--base-env", base)
			if code != c.exitCode {
				t.Fatalf("exit = %d, want %d\nstdout: %s", code, c.exitCode, out)
			}
			for _, want := range c.want {
				if !strings.Contains(out, want) {
					t.Errorf("report missing %q:\n%s", want, out)
				}
			}
			for _, secret := range realWorldSecrets {
				if strings.Contains(out, secret) {
					t.Errorf("redaction leaked %q in default report", secret)
				}
			}
			if strings.Contains(errOut, "panic:") || strings.Contains(errOut, "goroutine ") {
				t.Errorf("panic trace in stderr:\n%s", errOut)
			}

			_, again, _ := run(t, "check", path, "--base-env", base)
			if again != out {
				t.Errorf("text report not byte-identical across runs")
			}

			_, jsonA, _ := run(t, "check", path, "--base-env", base, "--format", "json")
			_, jsonB, _ := run(t, "check", path, "--base-env", base, "--format", "json")
			if jsonA != jsonB {
				t.Errorf("json report not byte-identical across runs")
			}
		})
	}
}

func TestRealWorldShowValuesOptsIn(t *testing.T) {
	path := filepath.Join("..", "..", "fixtures", "realworld", "01-compose-export.env")
	base := filepath.Join("..", "..", "fixtures", "realworld", "base-env.json")
	code, out, errOut := run(t, "check", path, "--base-env", base, "--show-values", "--only-key", "SECRET_KEY")
	if code != ExitDrift {
		t.Fatalf("exit = %d, want %d", code, ExitDrift)
	}
	if !strings.Contains(out, "r3al-l00king-synth3tic") {
		t.Errorf("--show-values did not reveal the interpolated secret:\n%s", out)
	}
	if !strings.Contains(errOut, "--show-values is enabled") {
		t.Errorf("missing stderr warning:\n%s", errOut)
	}
}

func TestRealWorldShellPayloadsNeverExecute(t *testing.T) {
	path := filepath.Join("..", "..", "fixtures", "realworld", "05-shell-payload.env")
	code, out, errOut := run(t, "check", path, "--fail-on", "never")
	if code != ExitOK {
		t.Fatalf("exit = %d, want %d\nstdout: %s", code, ExitOK, out)
	}
	if !strings.Contains(out, "ENV_VALUE_DRIFT") {
		t.Errorf("payload scenario reported no drift:\n%s", out)
	}
	if strings.Contains(errOut, "panic:") {
		t.Errorf("panic trace in stderr:\n%s", errOut)
	}
}
