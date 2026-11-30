# ADR-0003: Hermetic execution

**Status:** accepted (frozen for v0.1)

## Context

Environment-comparison tools are a classic exfiltration and injection vector:
host environment leakage, shell execution of file content, telemetry.

## Decision

EnvDrift executes hermetically:

- no network access and no telemetry;
- no host-environment inheritance — the base environment is empty unless
  explicitly supplied via `--base-env` (JSON, string values only);
- no shell execution of input content;
- deterministic output (no timestamps, stable ordering).

## Consequences

- Identical inputs and options produce byte-identical reports on any machine.
- Users who need host variables must pass them explicitly and deliberately.
- Security fixtures (terminal escape injection, `$(...)` payloads, secret-
  bearing parser errors) are part of CI.
