# ADR-0001: Independent adapters, no shared universal parser

**Status:** accepted (frozen for v0.1)

## Context

The four certified readers genuinely disagree on parsing, quoting,
interpolation, and error recovery. A single shared "universal" dotenv parser
would silently impose one reader's semantics on all profiles and hide exactly
the drift EnvDrift exists to expose.

## Decision

Each profile gets an independent adapter with no shared parsing core:

- `docker-cli` and `compose` call the pinned upstream Go code directly.
- `node-dotenv` and `python-dotenv` are source-faithful, bug-compatible Go
  ports of the pinned implementations, including surprising behavior.

Adapters are certified independently against upstream oracles.

## Consequences

- More code and more certification work, but observed disagreement is real,
  not an artifact of a shared implementation.
- A bug in one adapter cannot corrupt another profile's outcome.
- Adapters must never "fix" upstream behavior; deviations are documented, not
  corrected.
