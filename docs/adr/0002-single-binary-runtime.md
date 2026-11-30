# ADR-0002: Single pure-Go binary runtime

**Status:** accepted (frozen for v0.1)

## Context

Node and Python readers must be comparable without requiring Node or Python on
the user's machine, and results must be reproducible anywhere.

## Decision

Ship one self-contained, pure-Go binary. The Node and Python profiles are
hand-ported to Go and certified bug-compatible against the pinned upstream
implementations. The real Node/Python/Go upstream code runs **only** in CI as
oracle runners, never as production subprocesses of the binary.

## Consequences

- Zero runtime dependencies; works identically on Linux, macOS, and Windows.
- Ports must be re-certified against the pinned oracle whenever they change
  (fixed-seed differential testing in CI).
- Certification, not translation, is the source of truth for port behavior.
