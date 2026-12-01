package core

import "testing"

func TestValueStatesAreDistinctContractStrings(t *testing.T) {
	states := []ValueState{StateMissing, StateNull, StateEmpty, StateString}
	seen := map[ValueState]bool{}
	for _, s := range states {
		if seen[s] {
			t.Fatalf("duplicate state %q", s)
		}
		seen[s] = true
	}
	if StateMissing != "missing" || StateNull != "null" || StateEmpty != "empty" || StateString != "string" {
		t.Fatalf("state strings must match the contract")
	}
}

func TestRuleIDsMatchContract(t *testing.T) {
	want := []string{
		"ENV_PARSE_ACCEPTANCE_DRIFT",
		"ENV_KEY_PRESENCE_DRIFT",
		"ENV_NULLNESS_DRIFT",
		"ENV_VALUE_DRIFT",
		"ENV_ANALYSIS_INCOMPLETE",
	}
	got := []string{RuleParseAcceptanceDrift, RuleKeyPresenceDrift, RuleNullnessDrift, RuleValueDrift, RuleAnalysisIncomplete}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("rule[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
