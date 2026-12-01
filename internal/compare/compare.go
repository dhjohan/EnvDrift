package compare

import (
	"sort"

	"github.com/envdrift/envdrift/internal/core"
)

type Options struct {
	OnlyKey     string
	Ignore      []string
	FailOnNever bool
}

func Compare(results []core.ProfileResult, opts Options) []core.Finding {
	accepted := make([]core.ProfileResult, 0, len(results))
	for _, result := range results {
		if result.Accepted {
			accepted = append(accepted, result)
		}
	}
	if len(accepted) == 0 {
		return nil
	}

	findings := make([]core.Finding, 0)
	if len(accepted) != len(results) {
		perProfile := make(map[string]core.ProfileKeyState, len(results))
		for _, result := range results {
			accepted := result.Accepted
			perProfile[result.Profile] = core.ProfileKeyState{
				State:    core.StateMissing,
				Accepted: &accepted,
			}
		}
		findings = append(findings, core.Finding{
			RuleID:     core.RuleParseAcceptanceDrift,
			Key:        "",
			PerProfile: perProfile,
			Detail:     "Profiles disagree on whether the input was accepted.",
		})
	}

	keySet := make(map[string]struct{})
	for _, result := range accepted {
		for key := range result.Values {
			keySet[key] = struct{}{}
		}
	}
	keys := make([]string, 0, len(keySet))
	for key := range keySet {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if finding, ok := compareKey(key, accepted); ok {
			findings = append(findings, finding)
		}
	}

	sort.Slice(findings, func(i, j int) bool {
		if findings[i].RuleID != findings[j].RuleID {
			return findings[i].RuleID < findings[j].RuleID
		}
		return findings[i].Key < findings[j].Key
	})

	ignored := make(map[string]struct{}, len(opts.Ignore))
	for _, entry := range opts.Ignore {
		ignored[entry] = struct{}{}
	}
	filtered := make([]core.Finding, 0, len(findings))
	for _, finding := range findings {
		if opts.OnlyKey != "" && finding.RuleID != core.RuleParseAcceptanceDrift && finding.Key != opts.OnlyKey {
			continue
		}
		if _, ok := ignored[finding.RuleID+":"+finding.Key]; ok {
			finding.Ignored = true
		}
		filtered = append(filtered, finding)
	}
	return filtered
}

func compareKey(key string, results []core.ProfileResult) (core.Finding, bool) {
	perProfile := make(map[string]core.ProfileKeyState, len(results))
	values := make([]core.Value, len(results))
	missing := false
	null := false
	nonNull := false
	for i, result := range results {
		value, ok := result.Values[key]
		if !ok {
			value = core.Value{State: core.StateMissing}
			missing = true
		} else if value.State == core.StateNull {
			null = true
		} else {
			nonNull = true
		}
		values[i] = value
		perProfile[result.Profile] = core.ProfileKeyState{State: value.State}
	}

	ruleID := ""
	detail := ""
	switch {
	case missing:
		ruleID = core.RuleKeyPresenceDrift
		detail = "Key presence differs across accepted profiles."
	case null && nonNull:
		ruleID = core.RuleNullnessDrift
		detail = "Key nullness differs across accepted profiles."
	case !null:
		for _, value := range values[1:] {
			if value.Value != values[0].Value {
				ruleID = core.RuleValueDrift
				detail = "Key values differ across accepted profiles."
				break
			}
		}
	}
	if ruleID == "" {
		return core.Finding{}, false
	}
	return core.Finding{
		RuleID:     ruleID,
		Key:        key,
		PerProfile: perProfile,
		Detail:     detail,
	}, true
}

func ExitCode(results []core.ProfileResult, findings []core.Finding, incomplete bool, failOnNever bool) int {
	if incomplete {
		return 3
	}
	if !failOnNever {
		for _, finding := range findings {
			if !finding.Ignored {
				return 1
			}
		}
	}
	if len(results) > 0 {
		allRejected := true
		for _, result := range results {
			if result.Accepted {
				allRejected = false
				break
			}
		}
		if allRejected {
			return 4
		}
	}
	return 0
}
