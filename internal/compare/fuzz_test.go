package compare

import (
	"fmt"
	"testing"

	"github.com/dhjohan/EnvDrift/internal/core"
)

var fuzzProfileIDs = []string{"docker-cli", "compose", "node-dotenv", "python-dotenv"}

var fuzzStates = []core.ValueState{
	core.StateMissing,
	core.StateNull,
	core.StateEmpty,
	core.StateString,
}

var fuzzRuleIDs = map[string]bool{
	core.RuleParseAcceptanceDrift: true,
	core.RuleKeyPresenceDrift:     true,
	core.RuleNullnessDrift:        true,
	core.RuleValueDrift:           true,
	core.RuleAnalysisIncomplete:   true,
}

func fuzzValue(state core.ValueState, idx int) string {
	if state == core.StateString {
		return fmt.Sprintf("v%d", idx)
	}
	return ""
}

func fuzzResultsFromSeed(seed []byte) []core.ProfileResult {
	results := make([]core.ProfileResult, 0, len(fuzzProfileIDs))
	for i, id := range fuzzProfileIDs {
		b := byte(0)
		if len(seed) > 0 {
			b = seed[i%len(seed)]
		}
		accepted := b%3 != 0
		values := map[string]core.Value{}
		for k, key := range []string{"A", "B"} {
			if len(seed) <= 4+k {
				continue
			}
			sv := seed[(4+k)%len(seed)]
			state := fuzzStates[int(sv)%len(fuzzStates)]
			values[key] = core.Value{State: state, Value: fuzzValue(state, i)}
		}
		results = append(results, core.ProfileResult{Profile: id, Accepted: accepted, Values: values})
	}
	return results
}

func fuzzFindingsEqual(a, b []core.Finding) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].RuleID != b[i].RuleID || a[i].Key != b[i].Key || a[i].Ignored != b[i].Ignored {
			return false
		}
	}
	return true
}

func fuzzFindingsSorted(findings []core.Finding) bool {
	for i := 1; i < len(findings); i++ {
		if findings[i-1].RuleID > findings[i].RuleID {
			return false
		}
		if findings[i-1].RuleID == findings[i].RuleID && findings[i-1].Key > findings[i].Key {
			return false
		}
	}
	return true
}

func fuzzAnyAccepted(results []core.ProfileResult) bool {
	for _, r := range results {
		if r.Accepted {
			return true
		}
	}
	return false
}

func FuzzCompareInvariants(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte("A=1\n"))
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add([]byte{0xff, 0x00, 0x03, 0x07, 0x01, 0x02, 0x00, 0x04})
	f.Fuzz(func(t *testing.T, seed []byte) {
		results := fuzzResultsFromSeed(seed)
		opts := Options{}
		if len(seed) > 6 {
			opts.OnlyKey = "B"
		}
		if len(seed) > 7 && seed[7]%2 == 0 {
			opts.Ignore = []string{core.RuleValueDrift + ":A"}
		}

		got1 := Compare(results, opts)
		got2 := Compare(results, opts)
		if !fuzzFindingsEqual(got1, got2) {
			t.Fatalf("comparator not deterministic on seed %q: %v vs %v", seed, got1, got2)
		}
		if !fuzzFindingsSorted(got1) {
			t.Fatalf("findings not sorted by rule then key on seed %q: %v", seed, got1)
		}
		for _, finding := range got1 {
			if !fuzzRuleIDs[finding.RuleID] {
				t.Fatalf("unknown rule %q on seed %q", finding.RuleID, seed)
			}
			if opts.OnlyKey != "" && finding.RuleID != core.RuleParseAcceptanceDrift && finding.Key != opts.OnlyKey {
				t.Fatalf("only-key %q not honored for finding %+v", opts.OnlyKey, finding)
			}
		}

		nonIgnored := false
		for _, finding := range got1 {
			if !finding.Ignored {
				nonIgnored = true
				break
			}
		}

		code := ExitCode(results, got1, false, false)
		if code != 0 && code != 1 && code != 4 {
			t.Fatalf("comparator exit code out of contract: %d", code)
		}
		if nonIgnored && code != 1 {
			t.Fatalf("non-ignored findings must exit 1, got %d", code)
		}
		if !nonIgnored {
			want := 0
			if !fuzzAnyAccepted(results) {
				want = 4
			}
			if code != want {
				t.Fatalf("no non-ignored findings: want exit %d, got %d", want, code)
			}
		}

		if ExitCode(results, got1, true, false) != 3 {
			t.Fatalf("incomplete must dominate precedence")
		}
		neverCode := ExitCode(results, got1, false, true)
		if fuzzAnyAccepted(results) && neverCode != 0 {
			t.Fatalf("fail-on never with an accepted result must exit 0, got %d", neverCode)
		}
		if !fuzzAnyAccepted(results) && neverCode != 4 {
			t.Fatalf("fail-on never with all results rejected must exit 4, got %d", neverCode)
		}
	})
}
