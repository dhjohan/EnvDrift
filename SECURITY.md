# Security Policy

## Report a vulnerability

Report suspected vulnerabilities privately through
[GitHub private vulnerability reporting](https://github.com/dhjohan/EnvDrift/security/advisories/new).
Do not open a public issue for an unreported vulnerability.

**Never attach a real `.env` file, a real base-environment JSON, or any real
environment variable value to a report.** Bug reports must use synthetic,
sanitized samples only. See [docs/security.md](docs/security.md) for why and
for the redaction rules EnvDrift enforces.

## What EnvDrift does and does not do

EnvDrift is hermetic: no network access, no telemetry, no host-environment
inheritance, no shell execution, and no external runtimes. Reports are redacted
by default — per-key states and documented value lengths only, never raw
values. `--show-values` is opt-in and prints a stderr warning.

Scope of a "library-level" comparison: each profile reproduces the pinned
upstream parser's behavior on a single file, not the surrounding runtime.
Scope limits, hermeticity rules, and the secret-handling contract:
[docs/security.md](docs/security.md).