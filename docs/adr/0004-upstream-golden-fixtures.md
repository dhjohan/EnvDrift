# ADR-0004: Upstream-generated golden fixtures

**Status:** accepted (frozen for v0.1)

## Context

If EnvDrift generates its own expected outputs, it can never detect its own
bugs — the tests would be circular.

## Decision

Golden semantic outcomes are generated **only** by the pinned upstream
implementations running in isolated oracle runners (locked dependencies,
explicit simulated environment), with provenance recorded (upstream version,
fixture digest, acceptance, returned states, structured diagnostics).

Rules:

- Never regenerate expectations from EnvDrift itself.
- Never hand-adjust an upstream result to make it "more sensible".
- Committed fixtures contain only synthetic values.
- Permanent expected-failure (xfail) entries are forbidden.

## Consequences

- The oracle is the truth source; EnvDrift ports must match it with zero
  unexplained deviations.
- Oracle runners are test-only infrastructure with locked dependencies.
- Any corpus case must be classifiable as accepted, rejected, or
  incomplete/unsupported.
