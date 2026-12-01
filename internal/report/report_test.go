package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/envdrift/envdrift/internal/core"
)

func sampleReport(showValues bool) Report {
	return Report{
		ToolVersion: "0.1.0-dev",
		Input: Input{
			Source:       "fixture.env",
			DigestSHA256: strings.Repeat("a", 64),
			SizeBytes:    12,
			Encoding:     "utf-8",
			LineEnding:   "lf",
		},
		Options: Options{
			Profiles:   []string{"docker-cli", "compose"},
			Format:     "json",
			ShowValues: showValues,
			FailOn:     "drift",
			Ignore:     []string{},
		},
		Results: []core.ProfileResult{
			{
				Profile:  "docker-cli",
				Accepted: true,
				Values: map[string]core.Value{
					"FOO": {State: core.StateString, Value: "s3cr3t"},
				},
			},
			{
				Profile:  "compose",
				Accepted: true,
				Values: map[string]core.Value{
					"FOO": {State: core.StateString, Value: "héllo"},
				},
			},
		},
		Findings: []core.Finding{
			{
				RuleID: core.RuleValueDrift,
				Key:    "FOO",
				PerProfile: map[string]core.ProfileKeyState{
					"docker-cli": {State: core.StateString},
					"compose":    {State: core.StateString},
				},
			},
		},
		Releases: map[string]Release{
			"docker-cli": {Release: "v29.10.1", Commit: strings.Repeat("b", 40)},
			"compose":    {Release: "v2.17.0", Commit: strings.Repeat("c", 40)},
		},
		ExitCode: 1,
	}
}

func TestJSONDeterministic(t *testing.T) {
	r := sampleReport(false)
	var a, b bytes.Buffer
	if err := JSON(&a, r, false); err != nil {
		t.Fatal(err)
	}
	if err := JSON(&b, r, false); err != nil {
		t.Fatal(err)
	}
	if a.String() != b.String() {
		t.Fatalf("JSON output not deterministic")
	}
}

func TestJSONRedactsByDefault(t *testing.T) {
	r := sampleReport(false)
	var out bytes.Buffer
	if err := JSON(&out, r, false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "s3cr3t") {
		t.Fatalf("default JSON leaked a value: %s", out.String())
	}
	var txt bytes.Buffer
	if err := Text(&txt, r); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(txt.String(), "s3cr3t") {
		t.Fatalf("default text leaked a value: %s", txt.String())
	}
}

func TestJSONShowValues(t *testing.T) {
	r := sampleReport(true)
	var out bytes.Buffer
	if err := JSON(&out, r, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "s3cr3t") {
		t.Fatalf("--show-values output missing value: %s", out.String())
	}
}

func TestValueLengthIsBytes(t *testing.T) {
	r := sampleReport(false)
	var out bytes.Buffer
	if err := JSON(&out, r, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"valueLength":6`) {
		t.Fatalf("héllo must be 6 bytes, got: %s", out.String())
	}
}

func TestFileLevelFindingNullKey(t *testing.T) {
	r := sampleReport(false)
	r.Findings = []core.Finding{{
		RuleID:     core.RuleParseAcceptanceDrift,
		Key:        "",
		PerProfile: map[string]core.ProfileKeyState{},
	}}
	var out bytes.Buffer
	if err := JSON(&out, r, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"key":null`) {
		t.Fatalf("file-level finding must have null key: %s", out.String())
	}
}

func TestTextDeterministic(t *testing.T) {
	r := sampleReport(false)
	var a, b bytes.Buffer
	if err := Text(&a, r); err != nil {
		t.Fatal(err)
	}
	if err := Text(&b, r); err != nil {
		t.Fatal(err)
	}
	if a.String() != b.String() {
		t.Fatalf("text output not deterministic")
	}
}
