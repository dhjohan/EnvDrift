package compare

import (
	"reflect"
	"strings"
	"testing"

	"github.com/envdrift/envdrift/internal/core"
)

func TestCompareUniversalRejection(t *testing.T) {
	results := []core.ProfileResult{
		{
			Profile:  "alpha",
			Accepted: false,
			Values: map[string]core.Value{
				"PARTIAL": {State: core.StateString, Value: "alpha"},
			},
		},
		{
			Profile:  "beta",
			Accepted: false,
			Values: map[string]core.Value{
				"PARTIAL": {State: core.StateString, Value: "beta"},
			},
		},
	}

	findings := Compare(results, Options{})
	if len(findings) != 0 {
		t.Fatalf("Compare() returned %d findings, want 0: %#v", len(findings), findings)
	}
	if code := ExitCode(results, findings, false, false); code != 4 {
		t.Fatalf("ExitCode() = %d, want 4", code)
	}
	if code := ExitCode(results, findings, false, true); code != 4 {
		t.Fatalf("ExitCode() with failOnNever = %d, want 4", code)
	}
}

func TestCompareEmptyResults(t *testing.T) {
	findings := Compare(nil, Options{})
	if len(findings) != 0 {
		t.Fatalf("Compare(nil) returned %#v, want no findings", findings)
	}
	if code := ExitCode(nil, findings, false, false); code != 0 {
		t.Fatalf("ExitCode(nil) = %d, want 0", code)
	}
}

func TestCompareMixedAcceptance(t *testing.T) {
	results := []core.ProfileResult{
		{Profile: "alpha", Accepted: true, Values: map[string]core.Value{}},
		{Profile: "beta", Accepted: false, Diagnostic: "SECRET\n\x1b[31m", Values: map[string]core.Value{}},
		{Profile: "gamma", Accepted: true, Values: map[string]core.Value{}},
	}

	findings := Compare(results, Options{})
	if len(findings) != 1 {
		t.Fatalf("Compare() returned %d findings, want 1: %#v", len(findings), findings)
	}
	finding := findings[0]
	if finding.RuleID != core.RuleParseAcceptanceDrift || finding.Key != "" {
		t.Fatalf("finding identity = %q %q, want acceptance drift with an empty key", finding.RuleID, finding.Key)
	}
	if finding.Ignored {
		t.Fatal("acceptance finding is ignored without a matching ignore entry")
	}
	if len(finding.PerProfile) != len(results) {
		t.Fatalf("PerProfile has %d entries, want %d", len(finding.PerProfile), len(results))
	}
	for _, result := range results {
		state, ok := finding.PerProfile[result.Profile]
		if !ok {
			t.Errorf("PerProfile lacks %q", result.Profile)
			continue
		}
		if state.State != core.StateMissing {
			t.Errorf("PerProfile[%q].State = %q, want missing", result.Profile, state.State)
		}
		if state.Accepted == nil {
			t.Errorf("PerProfile[%q].Accepted is nil", result.Profile)
			continue
		}
		if *state.Accepted != result.Accepted {
			t.Errorf("PerProfile[%q].Accepted = %t, want %t", result.Profile, *state.Accepted, result.Accepted)
		}
	}
	if finding.Detail == "" || !strings.HasSuffix(finding.Detail, ".") {
		t.Errorf("Detail = %q, want a short sentence", finding.Detail)
	}
	if strings.Contains(finding.Detail, "SECRET") || strings.ContainsAny(finding.Detail, "\r\n\x1b") {
		t.Errorf("Detail contains unsanitized diagnostic data: %q", finding.Detail)
	}
}

func TestCompareQuarantinesRejectedProfileValues(t *testing.T) {
	results := []core.ProfileResult{
		{
			Profile:  "alpha",
			Accepted: true,
			Values: map[string]core.Value{
				"STABLE": {State: core.StateString, Value: "same"},
			},
		},
		{
			Profile:  "beta",
			Accepted: true,
			Values: map[string]core.Value{
				"STABLE": {State: core.StateString, Value: "same"},
			},
		},
		{
			Profile:  "rejected",
			Accepted: false,
			Values: map[string]core.Value{
				"REJECTED_ONLY": {State: core.StateString, Value: "partial"},
				"STABLE":        {State: core.StateString, Value: "different"},
				"NULL_ONLY":     {State: core.StateNull},
			},
		},
	}

	findings := Compare(results, Options{})
	if len(findings) != 1 || findings[0].RuleID != core.RuleParseAcceptanceDrift {
		t.Fatalf("Compare() = %#v, want only the acceptance finding", findings)
	}
	for _, finding := range findings {
		if finding.RuleID != core.RuleParseAcceptanceDrift {
			t.Errorf("rejected Values generated key-level finding %#v", finding)
		}
	}
}

func TestCompareBuildsUnionOfAcceptedKeys(t *testing.T) {
	results := []core.ProfileResult{
		{
			Profile:  "alpha",
			Accepted: true,
			Values: map[string]core.Value{
				"ALPHA":  {State: core.StateString, Value: "a"},
				"SHARED": {State: core.StateString, Value: "same"},
			},
		},
		{
			Profile:  "beta",
			Accepted: true,
			Values: map[string]core.Value{
				"BETA":   {State: core.StateEmpty, Value: ""},
				"SHARED": {State: core.StateString, Value: "same"},
			},
		},
	}

	findings := Compare(results, Options{})
	if len(findings) != 2 {
		t.Fatalf("Compare() returned %d findings, want 2: %#v", len(findings), findings)
	}
	want := []core.Finding{
		{
			RuleID: core.RuleKeyPresenceDrift,
			Key:    "ALPHA",
			PerProfile: map[string]core.ProfileKeyState{
				"alpha": {State: core.StateString},
				"beta":  {State: core.StateMissing},
			},
			Detail: "Key presence differs across accepted profiles.",
		},
		{
			RuleID: core.RuleKeyPresenceDrift,
			Key:    "BETA",
			PerProfile: map[string]core.ProfileKeyState{
				"alpha": {State: core.StateMissing},
				"beta":  {State: core.StateEmpty},
			},
			Detail: "Key presence differs across accepted profiles.",
		},
	}
	if !reflect.DeepEqual(findings, want) {
		t.Fatalf("Compare() = %#v, want %#v", findings, want)
	}
	for _, finding := range findings {
		for profile, state := range finding.PerProfile {
			if state.Accepted != nil {
				t.Errorf("finding %q PerProfile[%q].Accepted = %v, want nil", finding.Key, profile, *state.Accepted)
			}
		}
	}
}

func TestCompareKeyFindingPrecedence(t *testing.T) {
	tests := []struct {
		name     string
		results  []core.ProfileResult
		wantRule string
	}{
		{
			name: "presence before nullness and value",
			results: []core.ProfileResult{
				{Profile: "alpha", Accepted: true, Values: map[string]core.Value{}},
				{Profile: "beta", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateNull}}},
				{Profile: "gamma", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateString, Value: "value"}}},
			},
			wantRule: core.RuleKeyPresenceDrift,
		},
		{
			name: "nullness before value",
			results: []core.ProfileResult{
				{Profile: "alpha", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateNull}}},
				{Profile: "beta", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateEmpty, Value: ""}}},
				{Profile: "gamma", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateString, Value: "different"}}},
			},
			wantRule: core.RuleNullnessDrift,
		},
		{
			name: "value after presence and nullness",
			results: []core.ProfileResult{
				{Profile: "alpha", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateEmpty, Value: ""}}},
				{Profile: "beta", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateString, Value: "different"}}},
			},
			wantRule: core.RuleValueDrift,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := Compare(tt.results, Options{})
			if len(findings) != 1 {
				t.Fatalf("Compare() returned %d findings, want 1: %#v", len(findings), findings)
			}
			if findings[0].RuleID != tt.wantRule || findings[0].Key != "KEY" {
				t.Fatalf("finding = %q %q, want %q KEY", findings[0].RuleID, findings[0].Key, tt.wantRule)
			}
		})
	}
}

func TestCompareMissingAndNullIsPresenceDrift(t *testing.T) {
	results := []core.ProfileResult{
		{Profile: "alpha", Accepted: true, Values: map[string]core.Value{}},
		{Profile: "beta", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateNull}}},
	}

	findings := Compare(results, Options{})
	if len(findings) != 1 || findings[0].RuleID != core.RuleKeyPresenceDrift {
		t.Fatalf("Compare() = %#v, want one presence finding", findings)
	}
	wantStates := map[string]core.ValueState{"alpha": core.StateMissing, "beta": core.StateNull}
	for profile, want := range wantStates {
		if got := findings[0].PerProfile[profile].State; got != want {
			t.Errorf("PerProfile[%q].State = %q, want %q", profile, got, want)
		}
	}
}

func TestCompareEmptyAndConcreteStringValueDrift(t *testing.T) {
	results := []core.ProfileResult{
		{Profile: "alpha", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateEmpty, Value: ""}}},
		{Profile: "beta", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateString, Value: "value"}}},
	}

	findings := Compare(results, Options{})
	if len(findings) != 1 || findings[0].RuleID != core.RuleValueDrift {
		t.Fatalf("Compare() = %#v, want one value finding", findings)
	}
	if findings[0].PerProfile["alpha"].State != core.StateEmpty || findings[0].PerProfile["beta"].State != core.StateString {
		t.Fatalf("PerProfile states = %#v, want empty and string", findings[0].PerProfile)
	}
	if strings.Contains(findings[0].Detail, "value") && strings.Contains(findings[0].Detail, "value\"") {
		t.Fatalf("Detail may expose a concrete value: %q", findings[0].Detail)
	}
}

func TestCompareConcreteValuesAreByteExact(t *testing.T) {
	results := []core.ProfileResult{
		{Profile: "alpha", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateString, Value: "e\u0301"}}},
		{Profile: "beta", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateString, Value: "\u00e9"}}},
	}

	findings := Compare(results, Options{})
	if len(findings) != 1 || findings[0].RuleID != core.RuleValueDrift {
		t.Fatalf("Compare() = %#v, want exact value drift", findings)
	}
}

func TestCompareEquivalentOutcomesProduceNoFindings(t *testing.T) {
	results := []core.ProfileResult{
		{
			Profile:  "alpha",
			Accepted: true,
			Values: map[string]core.Value{
				"EMPTY":  {State: core.StateEmpty, Value: ""},
				"NULL":   {State: core.StateNull},
				"STRING": {State: core.StateString, Value: "same"},
			},
		},
		{
			Profile:  "beta",
			Accepted: true,
			Values: map[string]core.Value{
				"EMPTY":  {State: core.StateEmpty, Value: ""},
				"NULL":   {State: core.StateNull},
				"STRING": {State: core.StateString, Value: "same"},
			},
		},
	}

	if findings := Compare(results, Options{}); len(findings) != 0 {
		t.Fatalf("Compare() = %#v, want no findings", findings)
	}
}

func TestCompareSortsFindingsByRuleThenKey(t *testing.T) {
	results := []core.ProfileResult{
		{
			Profile:  "alpha",
			Accepted: true,
			Values: map[string]core.Value{
				"Z_PRESENCE": {State: core.StateString, Value: "z"},
				"A_PRESENCE": {State: core.StateString, Value: "a"},
				"B_NULL":     {State: core.StateNull},
				"Z_VALUE":    {State: core.StateString, Value: "z"},
				"A_VALUE":    {State: core.StateString, Value: "a"},
			},
		},
		{
			Profile:  "beta",
			Accepted: true,
			Values: map[string]core.Value{
				"B_NULL":  {State: core.StateEmpty, Value: ""},
				"Z_VALUE": {State: core.StateString, Value: "z2"},
				"A_VALUE": {State: core.StateString, Value: "a2"},
			},
		},
		{Profile: "rejected", Accepted: false},
	}
	want := [][2]string{
		{core.RuleKeyPresenceDrift, "A_PRESENCE"},
		{core.RuleKeyPresenceDrift, "Z_PRESENCE"},
		{core.RuleNullnessDrift, "B_NULL"},
		{core.RuleParseAcceptanceDrift, ""},
		{core.RuleValueDrift, "A_VALUE"},
		{core.RuleValueDrift, "Z_VALUE"},
	}

	first := Compare(results, Options{})
	second := Compare(results, Options{})
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated comparisons differ:\nfirst: %#v\nsecond: %#v", first, second)
	}
	if len(first) != len(want) {
		t.Fatalf("Compare() returned %d findings, want %d: %#v", len(first), len(want), first)
	}
	for i, expected := range want {
		if first[i].RuleID != expected[0] || first[i].Key != expected[1] {
			t.Errorf("finding[%d] = %q %q, want %q %q", i, first[i].RuleID, first[i].Key, expected[0], expected[1])
		}
	}
}

func TestCompareOnlyKeyKeepsFileLevelFinding(t *testing.T) {
	results := []core.ProfileResult{
		{
			Profile:  "alpha",
			Accepted: true,
			Values: map[string]core.Value{
				"KEEP": {State: core.StateString, Value: "one"},
				"DROP": {State: core.StateString, Value: "one"},
			},
		},
		{
			Profile:  "beta",
			Accepted: true,
			Values: map[string]core.Value{
				"KEEP": {State: core.StateString, Value: "two"},
				"DROP": {State: core.StateString, Value: "two"},
			},
		},
		{Profile: "rejected", Accepted: false},
	}

	findings := Compare(results, Options{OnlyKey: "KEEP"})
	if len(findings) != 2 {
		t.Fatalf("Compare() returned %d findings, want 2: %#v", len(findings), findings)
	}
	if findings[0].RuleID != core.RuleParseAcceptanceDrift || findings[0].Key != "" {
		t.Errorf("finding[0] = %#v, want file-level acceptance drift", findings[0])
	}
	if findings[1].RuleID != core.RuleValueDrift || findings[1].Key != "KEEP" {
		t.Errorf("finding[1] = %#v, want KEEP value drift", findings[1])
	}

	findings = Compare(results, Options{OnlyKey: "ABSENT"})
	if len(findings) != 1 || findings[0].RuleID != core.RuleParseAcceptanceDrift {
		t.Fatalf("OnlyKey with no matching key = %#v, want only acceptance drift", findings)
	}
}

func TestCompareIgnoreMarksFindingAndSuppressesExitOne(t *testing.T) {
	results := []core.ProfileResult{
		{Profile: "alpha", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateString, Value: "one"}}},
		{Profile: "beta", Accepted: true, Values: map[string]core.Value{"KEY": {State: core.StateString, Value: "two"}}},
	}
	ignore := core.RuleValueDrift + ":KEY"

	findings := Compare(results, Options{Ignore: []string{ignore, core.RuleKeyPresenceDrift + ":KEY"}})
	if len(findings) != 1 {
		t.Fatalf("Compare() returned %d findings, want ignored finding to remain: %#v", len(findings), findings)
	}
	if !findings[0].Ignored {
		t.Fatal("matching finding was not marked ignored")
	}
	if code := ExitCode(results, findings, false, false); code != 0 {
		t.Fatalf("ExitCode() with only ignored drift = %d, want 0", code)
	}

	unignored := Compare(results, Options{Ignore: []string{core.RuleValueDrift + ":OTHER"}})
	if len(unignored) != 1 || unignored[0].Ignored {
		t.Fatalf("non-matching ignore entry changed finding: %#v", unignored)
	}
	if code := ExitCode(results, unignored, false, false); code != 1 {
		t.Fatalf("ExitCode() with unignored drift = %d, want 1", code)
	}
}

func TestCompareIgnoreAcceptanceRequiresExactEmptyKeyEntry(t *testing.T) {
	results := []core.ProfileResult{
		{Profile: "alpha", Accepted: true},
		{Profile: "beta", Accepted: false},
	}

	findings := Compare(results, Options{Ignore: []string{core.RuleParseAcceptanceDrift + ":OTHER"}})
	if len(findings) != 1 || findings[0].Ignored {
		t.Fatalf("non-exact acceptance ignore = %#v, want unignored finding", findings)
	}
	findings = Compare(results, Options{Ignore: []string{core.RuleParseAcceptanceDrift + ":"}})
	if len(findings) != 1 || !findings[0].Ignored {
		t.Fatalf("exact acceptance ignore = %#v, want ignored finding", findings)
	}
}

func TestExitCodeWithIgnoredAndUnignoredFindings(t *testing.T) {
	results := []core.ProfileResult{{Profile: "alpha", Accepted: true}}
	findings := []core.Finding{
		{RuleID: core.RuleValueDrift, Key: "A", Ignored: true},
		{RuleID: core.RuleValueDrift, Key: "B", Ignored: false},
	}
	if code := ExitCode(results, findings, false, false); code != 1 {
		t.Fatalf("ExitCode() = %d, want 1 for an unignored finding", code)
	}
	if code := ExitCode(results, findings, false, true); code != 0 {
		t.Fatalf("ExitCode() with failOnNever = %d, want 0", code)
	}
}

func TestExitCodePrecedence(t *testing.T) {
	accepted := []core.ProfileResult{{Profile: "alpha", Accepted: true}}
	rejected := []core.ProfileResult{
		{Profile: "alpha", Accepted: false},
		{Profile: "beta", Accepted: false},
	}
	drift := []core.Finding{{RuleID: core.RuleValueDrift, Key: "KEY"}}
	ignored := []core.Finding{{RuleID: core.RuleValueDrift, Key: "KEY", Ignored: true}}
	tests := []struct {
		name        string
		results     []core.ProfileResult
		findings    []core.Finding
		incomplete  bool
		failOnNever bool
		want        int
	}{
		{name: "clean", results: accepted, want: 0},
		{name: "drift", results: accepted, findings: drift, want: 1},
		{name: "ignored drift", results: accepted, findings: ignored, want: 0},
		{name: "fail on never suppresses drift", results: accepted, findings: drift, failOnNever: true, want: 0},
		{name: "universal rejection", results: rejected, want: 4},
		{name: "fail on never preserves universal rejection", results: rejected, failOnNever: true, want: 4},
		{name: "drift precedes universal rejection", results: rejected, findings: drift, want: 1},
		{name: "ignored drift allows universal rejection", results: rejected, findings: ignored, want: 4},
		{name: "incomplete precedes drift", results: accepted, findings: drift, incomplete: true, want: 3},
		{name: "incomplete precedes universal rejection and fail on never", results: rejected, findings: drift, incomplete: true, failOnNever: true, want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExitCode(tt.results, tt.findings, tt.incomplete, tt.failOnNever); got != tt.want {
				t.Fatalf("ExitCode() = %d, want %d", got, tt.want)
			}
		})
	}
}
