package core

type ValueState string

const (
	StateMissing ValueState = "missing"
	StateNull    ValueState = "null"
	StateEmpty   ValueState = "empty"
	StateString  ValueState = "string"
)

const (
	RuleParseAcceptanceDrift = "ENV_PARSE_ACCEPTANCE_DRIFT"
	RuleKeyPresenceDrift     = "ENV_KEY_PRESENCE_DRIFT"
	RuleNullnessDrift        = "ENV_NULLNESS_DRIFT"
	RuleValueDrift           = "ENV_VALUE_DRIFT"
	RuleAnalysisIncomplete   = "ENV_ANALYSIS_INCOMPLETE"
)

type Value struct {
	State ValueState
	Value string
}

type ProfileResult struct {
	Profile    string
	Accepted   bool
	Diagnostic string
	Values     map[string]Value
}

type Profile interface {
	ID() string
	Run(data []byte, baseEnv map[string]string) ProfileResult
}

type LocationConfidence string

const (
	LocationExact       LocationConfidence = "exact"
	LocationApproximate LocationConfidence = "approximate"
	LocationFile        LocationConfidence = "file"
)

type Origin struct {
	Profile    string
	Line       int
	Confidence LocationConfidence
}

type ProfileKeyState struct {
	State    ValueState
	Accepted *bool
}

type Finding struct {
	RuleID     string
	Key        string
	PerProfile map[string]ProfileKeyState
	Detail     string
	Ignored    bool
}
