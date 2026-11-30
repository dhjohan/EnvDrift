# ADR-0005: Fail-closed on unsupported behavior

**Status:** accepted (frozen for v0.1)

## Context

When EnvDrift cannot analyze something within its certified envelope — invalid
or uncertified encodings, malformed base environments, oversized input without
an explicit override, partial parses — the safe answer is "we don't know", not
"looks compatible".

## Decision

Unsupported or invalid analysis never produces a compatibility pass:

- incomplete/uncertified analysis → `ENV_ANALYSIS_INCOMPLETE` and exit `3`;
- every selected reader rejecting the input → exit `4`;
- execution/CLI/I/O/configuration errors → exit `2` (highest precedence).

Filtering (`--only-key`, `--ignore`) and `--fail-on never` can never hide these
outcomes.

## Consequences

- CI and agents can trust a `0` exit: it means a complete, certified
  comparison found no non-ignored drift.
- Partial parses are quarantined and contribute only acceptance + diagnostics.
