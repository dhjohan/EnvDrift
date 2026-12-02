# AGENTS.md

Orientation for AI agents and contributors on EnvDrift: a single-binary Go CLI
that compares how four pinned dotenv implementations parse the same file,
exposing configuration drift before deployment. Design posture: pure-Go,
stdlib-first, hermetic (no network, telemetry, host-environment inheritance, or
shell execution), and deterministic (byte-identical output, no timestamps).

Normative specs live in `docs/` — behavioral contract `docs/behavior.md`
(frozen for v0.1), architecture and dependency boundaries `docs/architecture.md`,
profile pins `docs/profiles.md`, secret safety `docs/security.md`, report schema
`docs/json-schema.md`, benchmarks `docs/benchmarks.md`.

## Repository map

- `cmd/envdrift/` — binary entrypoint. `internal/cli` — command dispatch, flags,
  exit codes. `internal/core` — shared contracts and pure types.
  `internal/{input,compare,report}` — domain services.
  `internal/adapters/<profile>/` — one folder per reader. `internal/version` — constant.
- `profiles/` — embedded certification manifest + loader (machine source of truth).
- `oracle/` — test-only runners (separate Go module). `fixtures/`, `schemas/`, `docs/`.
- Boundaries (compile-enforced via Go `internal/`, asserted by
  `cmd/envdrift/architecture_test.go`): `cmd/envdrift -> internal/cli -> domain`;
  `report`, `compare`, and `adapters` depend only on `core`; `core` is
  dependency-free; every adapter is feature-isolated; the binary never imports
  `oracle/`. Full map and allowed edges: `docs/architecture.md`.
- Externally reachable entry points and their observable proof criteria:
  `docs/feature-map.md` (each maps to a `scripts/verify` probe).

## Commands

- `CHECK_COMMAND`: `make check` (Unix) or `scripts/check.ps1` (Windows PowerShell)
  — runs `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...` (unit tests
  + the architecture boundary, timing-hack, and comment-discipline rules), fail-fast.
- `VERIFY_COMMAND`: `make verify` (Unix) or `scripts/verify.ps1` (Windows) — builds
  the real binary and runs it on representative inputs, asserting exit codes and
  output (end-to-end proof the shipped CLI works). It also runs as an
  **informational** CI job on every PR (reports, does not gate merges). `make
  check-race` runs the race detector where a C toolchain (cgo) is available.
- Oracles (test-only): `python oracle/run_all.py --setup --write` to (re)generate
  goldens; `--check` verifies reproducibility. Never regenerate expectations from
  EnvDrift itself.
- Windows PowerShell: use `;` as the command separator (not `&&`) and `Select-String`
  instead of `grep`. Enable the pre-commit hook once: `git config core.hooksPath scripts/hooks`.

## Engineering standards (judgment)

- Code is memory: never copy an existing hack; clean the adjacent debt you touch.
- Fix root causes only: no check suppressions, no timing/retry hacks, no weakened flags;
  never bypass the boundary, timing, or comment rules with inline ignores.
- Omit comments and unsolicited documentation: keep source comment-free and put
  rationale in `docs/`.
- Graduate recurring corrections into deterministic checks
  (`cmd/envdrift/architecture_test.go` and the gate) rather than adding prose here.

## Verification protocol

- Static checks are necessary, not sufficient: passing `CHECK_COMMAND` does not
  complete a task. Verify changed behavior end-to-end against the live binary with
  `VERIFY_COMMAND` and attach concrete proof (exit codes, sanitized output, or
  gate/verify output) to the PR.
- Merging to `main` requires green CI; branch protection requires the `fmt + vet`,
  `test`, and `build` checks on all three OSes. The `verify` job is informational
  (non-required) until it proves stable, then can be promoted to a required check.

## Project essentials (authoritative in `docs/`)

- Frozen contract — value states, finding IDs, exit-code precedence `2 -> 3 -> 1 -> 4 -> 0`,
  input/base-env/filtering/redaction rules, determinism: `docs/behavior.md`.
- Pins live only in `profiles/manifest.json`; never upgrade unattended; changing a pin
  requires the full certification suite (`docs/profiles.md`).
- Golden outcomes come only from the pinned oracle runners; fixtures are synthetic only;
  CI runs on Linux, macOS, and Windows (`docs/oracle/README.md`).
- `schemas/report.schema.json` is additive and backward-compatible only; reports are
  redacted by default; the input file is opened read-only (`docs/security.md`).