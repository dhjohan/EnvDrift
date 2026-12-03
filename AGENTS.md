# AGENTS.md

Orientation for AI agents and contributors on EnvDrift: a single-binary Go CLI
that compares how four pinned dotenv implementations parse the same file,
exposing configuration drift before deployment. Design posture: pure-Go,
stdlib-first, hermetic (no network, telemetry, host-environment inheritance, or
shell execution), and deterministic (byte-identical output, no timestamps).
Normative specs live in `docs/`: `behavior.md` (frozen contract), `architecture.md`
(boundaries), `profiles.md`, `security.md`, `json-schema.md`, `benchmarks.md`.

## Repository map

- `cmd/envdrift/` — binary entrypoint. `internal/cli` — dispatch, flags, exit codes.
  `internal/core` — shared contracts and pure types. `internal/{input,compare,report}`
  — domain services. `internal/adapters/<profile>/` — one per reader. `internal/version`.
- `profiles/` — embedded certification manifest + loader (machine source of truth).
  `oracle/` — test-only runners (separate Go module). Also `fixtures/`, `schemas/`, `docs/`.
- Boundaries (compile-enforced via Go `internal/`, asserted by
  `cmd/envdrift/architecture_test.go`): `cmd/envdrift -> internal/cli -> domain`;
  `report`, `compare`, and `adapters` depend only on `core`; `core` is dependency-free;
  adapters are feature-isolated; the binary never imports `oracle/` (map: `docs/architecture.md`).
- Externally reachable entry points and their proof criteria: `docs/feature-map.md` (each maps to a `scripts/verify` probe).

## Commands

- `CHECK_COMMAND`: `make check` / `scripts/check.ps1` (Windows PowerShell) — runs
  `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...` (unit + boundary,
  timing-hack, footgun, and comment-discipline rules), fail-fast.
- `VERIFY_COMMAND`: `make verify` / `scripts/verify.ps1` (Windows) — builds the real
  binary and runs it on representative inputs, asserting exit codes and output; also a
  required CI check on every PR. `make check-race` runs race where cgo is available.
- Oracles (test-only): `python oracle/run_all.py --setup --write` (re)generates goldens;
  `--check` verifies reproducibility. Never regenerate expectations from EnvDrift itself.
- Windows PowerShell: use `;` (not `&&`) and `Select-String` instead of `grep`.
  Enable the pre-commit hook once: `git config core.hooksPath scripts/hooks`.

## Standards and verification

- Code is memory; fix root causes only; no suppressed checks or hacks; keep source
  comment-free (rationale in `docs/`); graduate corrections into deterministic checks.
- Static checks are necessary, not sufficient: passing `CHECK_COMMAND` does not complete
  a task. Verify changed behavior end-to-end against the live binary with `VERIFY_COMMAND`
  and attach concrete proof (exit codes, sanitized output, or gate output) to the PR.
- Merging to `main` requires green CI; branch protection requires the `fmt + vet`, `test`,
  `build`, and `verify` checks on all three OSes, plus `race (ubuntu-latest)`.
- Frozen contract (value states, finding IDs, exit-code precedence
  `2 -> 3 -> 1 -> 4 -> 0`): `docs/behavior.md`. Pins: `profiles/manifest.json`
  (`docs/profiles.md`); goldens: pinned oracle runners (`oracle/README.md`); the report
  schema is additive and backward-compatible only (`docs/security.md`).
- Releases: hand-written notes live in `release-notes/<tag>.md`; the release workflow
  uses `--notes-file` when the file exists for the tag and falls back to generated
  notes otherwise, so a tag without one still ships.
- Anti-staleness: Dependabot (`.github/dependabot.yml`, weekly) keeps deps and
  action pins fresh; the weekly Pin watch (`scripts/pin_freshness.py`) files an
  issue when certified pins lag upstream. Recertify only via `docs/upstream-refresh.md`.