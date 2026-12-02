# AGENTS.md — EnvDrift

Instructions for AI agents and contributors working in this repository.

## Project overview

EnvDrift compares how four pinned dotenv implementations parse and resolve the same file, exposing configuration drift before deployment. v0.1 compares **library-level behavior** only — not Compose YAML resolution, final `process.env` population, or Docker daemon validation.

- Product promise and scope: [README.md](README.md)
- Normative behavioral contract: [docs/behavior.md](docs/behavior.md)
- Architecture and decision records: [docs/architecture.md](docs/architecture.md), `docs/adr/`

## Repo layout

- `cmd/envdrift/` — CLI entrypoint
- `internal/cli/`, `internal/version/` — command dispatch, flags, exit codes, version constant
- `internal/core/` — value states, findings, `Profile` interface, `ProfileResult`
- `internal/input/` — input loading (UTF-8/size/line endings), base-env validation
- `internal/compare/` — deterministic comparator + exit-code evaluation
- `internal/report/` — text and JSON (schema v1) renderers
- `internal/adapters/` — per-profile adapters (`dockercli`, `compose`, `nodedotenv`, `pythondotenv`)
- `profiles/` — pinned profile manifest (`manifest.json`, embedded into the binary) + loader
- `oracle/` — test-only oracle runners (separate Go module; locked Node/Python/Go deps) — never imported by the binary
- `fixtures/` — synthetic adversarial corpus + simulated base env
- `docs/` — specifications; `docs/adr/` — ADRs
- `schemas/` — JSON report schema v1
- `.github/workflows/` — CI (`ci.yml`) and oracle certification (`oracle.yml`)

## Commands

```sh
go test ./...        # unit tests (CI runs these on ubuntu / windows / macos)
gofmt -l .           # must print nothing (CI enforces)
go vet ./...
go build -o bin/envdrift ./cmd/envdrift
```

Single unified verification gate (format + vet + compile + tests, fail-fast):
`make check` (Unix) or `scripts/check.ps1` (Windows PowerShell). The same checks run
on every commit via the committed pre-commit hook (one-time local setup:
`git config core.hooksPath scripts/hooks`) and on every PR in CI — run the gate
before pushing. `make check-race` runs the race detector where a C toolchain (cgo)
is available.

Unix conveniences: `make fmt`, `make vet`, `make test`, `make build`. On Windows PowerShell use `;` as the command separator (not `&&`) and `Select-String` instead of `grep`.

## Code conventions

- Pure Go, stdlib-first, minimal third-party dependencies. No external runtimes (Node/Python) and no production subprocesses — upstream code runs only as CI oracles.
- **No code comments.** Agents must not add comments to code — no doc comments, no inline comments, no block comments. Keep code self-explanatory through clear naming and structure; documentation lives in `docs/`, `README.md`, and `AGENTS.md`, not in source files.
- gofmt-clean and vet-clean before committing.
- No network access, telemetry, host-environment inheritance, or shell execution anywhere in the binary.
- Deterministic output: no timestamps, stable ordering, byte-identical repeated runs.
- Redaction by default: reports expose states and value lengths, never raw values, unless `--show-values` is used.

## Profiles and pins

`profiles/manifest.json` is the single source of truth for certified profiles (upstream repo, release, commit, represented API + options, license, known limitations); `docs/profiles.md` mirrors it for humans. Changing a pin requires re-running the full certification suite — never upgrade unattended.

## Testing rules

- Golden semantic outcomes come **only** from the pinned upstream implementations running in isolated oracle runners — never regenerate expectations from EnvDrift itself, never hand-adjust them, never keep permanent xfails.
- Committed fixtures contain synthetic values only. Never commit real dotenv files or secrets.
- Every fixture must be classifiable as accepted / rejected / incomplete.
- Files under `internal/**/testdata/fuzz/**` are intentional Go fuzz crash-reproducer corpus (regression seeds); do not delete them as "cleanup".
- CI must pass on Linux, macOS, and Windows.
- Oracle workflow: `python oracle/run_all.py --setup --write` to (re)generate `oracle/outcomes/golden.jsonl`; `--check` must pass (deterministic and identical to the committed golden). Goldens are committed and reviewed like code; `oracle.yml` runs this on PRs touching `oracle/**`/`fixtures/**`, weekly, and on all three desktop OSes.

## Contract stability

- Finding IDs (`ENV_PARSE_ACCEPTANCE_DRIFT`, `ENV_KEY_PRESENCE_DRIFT`, `ENV_NULLNESS_DRIFT`, `ENV_VALUE_DRIFT`, `ENV_ANALYSIS_INCOMPLETE`), exit-code precedence (`2 → 3 → 1 → 4 → 0`), and value states (`missing` / `null` / `empty` / `string`) are machine-output compatibility contracts.
- `schemas/report.schema.json` is schema v1: additive, backward-compatible changes only.
- When behavior changes, update spec + tests + schema + docs in the same change.

## Workflow

- Work on feature branches (`phase-N-…`), open PRs to `main`. PR #1 carries Phase 0.
- Execution rule: build the truth oracle first, certify each adapter independently, and never advance presentation work ahead of behavioral correctness.
- Roadmap: Phase 0 done (PR #1), docs done (PR #2), Phase 1 done (PR #3 — oracle), Phase 2 done (PR #4 — vertical slice), Phase 3 done (PR #5 — Node adapter), Phase 4 done (PR #6 — Python adapter), Phase 5 done (PR #7 — SARIF + schema validation); Phase 6 in progress — hardening (fuzz targets + `hardening.yml` scheduled workflow, security fixtures, 5 public OSS fixtures, `docs/benchmarks.md`).

## Safety

- Never commit real secrets or real dotenv files; fixtures must be synthetic.
- Reports and diagnostics must never leak raw values by default, and terminal control characters must be sanitized before output.
