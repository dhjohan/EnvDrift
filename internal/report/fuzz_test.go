package report

import (
	"bytes"
	"testing"
	"unicode"

	"github.com/envdrift/envdrift/internal/core"
)

func canaryCheckable(content string) bool {
	if len(content) < 4 {
		return false
	}
	for _, r := range content {
		if !unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

func FuzzReportDeterministicAndRedacted(f *testing.F) {
	seeds := []string{"A=1\n", "KEY=\"unterminated\n", "A=\xff\x1b[31m\n", "export A=${VAR:-default}\r\n"}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, content string) {
		r := Report{
			ToolVersion: "0.1.0-dev",
			Input:       Input{Source: "fuzz.env", DigestSHA256: "", Encoding: "utf-8", LineEnding: "lf"},
			Options:     Options{Profiles: []string{"docker-cli"}, Format: "json"},
			Results: []core.ProfileResult{{
				Profile:  "docker-cli",
				Accepted: true,
				Values: map[string]core.Value{
					"FUZZ": {State: core.StateString, Value: content},
				},
			}},
			Findings: []core.Finding{{
				RuleID: core.RuleValueDrift,
				Key:    "FUZZ",
				PerProfile: map[string]core.ProfileKeyState{
					"docker-cli": {State: core.StateString},
				},
			}},
			Releases: map[string]Release{"docker-cli": {Release: "v29.10.1", Commit: "c48360f51c53d2029ab6721ad4d012f9e14df846"}},
			ExitCode: 1,
		}
		var j1, j2 bytes.Buffer
		if err := JSON(&j1, r, false); err != nil {
			t.Fatal(err)
		}
		if err := JSON(&j2, r, false); err != nil {
			t.Fatal(err)
		}
		if j1.String() != j2.String() {
			t.Fatal("JSON not deterministic")
		}
		if canaryCheckable(content) && bytes.Contains(j1.Bytes(), []byte(content)) {
			t.Fatalf("default JSON leaked the input value %q", content)
		}
		var s1, s2 bytes.Buffer
		if err := SARIF(&s1, r, false); err != nil {
			t.Fatal(err)
		}
		if err := SARIF(&s2, r, false); err != nil {
			t.Fatal(err)
		}
		if s1.String() != s2.String() {
			t.Fatal("SARIF not deterministic")
		}
		if canaryCheckable(content) && bytes.Contains(s1.Bytes(), []byte(content)) {
			t.Fatalf("SARIF leaked the input value %q", content)
		}
		var t1 bytes.Buffer
		if err := Text(&t1, r); err != nil {
			t.Fatal(err)
		}
		if canaryCheckable(content) && bytes.Contains(t1.Bytes(), []byte(content)) {
			t.Fatalf("text leaked the input value %q", content)
		}
	})
}
