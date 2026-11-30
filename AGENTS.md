# AGENTS.md — EnvDrift

Instructions for AI agents and contributors working in this repository.

## Project overview

EnvDrift compares how four pinned dotenv implementations parse and resolve the same file, exposing configuration drift before deployment. v0.1 compares **library-level behavior** only — not Compose YAML resolution, final `process.env` population, or Docker daemon validation.

- Product promise and scope: [README.md](README.md)
- Normative behavioral contract: [docs/behavior.md](docs/behavior.md)
- Architecture and decision records: [docs/architecture.md](docs/architecture.md), `docs/adr/`

## Repo layout

- `cmd/envdrift/` — CLI entrypoint
- `internal/cli/`, `internal/version/` — command dispatch, exit codes, version constant
- `profiles/` — pinned profile manifest (`manifest.json`, embedded into the binary) + loader
- `docs/` — specifications; `docs/adr/` — ADRs
- `schemas/` — JSON report schema v1
- `.github/workflows/` — CI

## Commands

```sh
go test ./...        # unit tests (CI runs these on ubuntu / windows / macos)
gofmt -l .           # must print nothing (CI enforces)
go vet ./...
go build -o bin/envdrift ./cmd/envdrift
```

Unix conveniences: `make fmt`, `make vet`, `make test`, `make build`. On Windows PowerShell use `;` as the command separator (not `&&`) and `Select-String` instead of `grep`.

## Code conventions

- Pure Go, stdlib-first, minimal third-party dependencies. No external runtimes (Node/Python) and no production subprocesses — upstream code runs only as CI oracles.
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
- CI must pass on Linux, macOS, and Windows.

## Contract stability

- Finding IDs (`ENV_PARSE_ACCEPTANCE_DRIFT`, `ENV_KEY_PRESENCE_DRIFT`, `ENV_NULLNESS_DRIFT`, `ENV_VALUE_DRIFT`, `ENV_ANALYSIS_INCOMPLETE`), exit-code precedence (`2 → 3 → 1 → 4 → 0`), and value states (`missing` / `null` / `empty` / `string`) are machine-output compatibility contracts.
- `schemas/report.schema.json` is schema v1: additive, backward-compatible changes only.
- When behavior changes, update spec + tests + schema + docs in the same change.

## Workflow

- Work on feature branches (`phase-N-…`), open PRs to `main`. PR #1 carries Phase 0.
- Execution rule: build the truth oracle first, certify each adapter independently, and never advance presentation work ahead of behavioral correctness.
- Roadmap: Phase 0 is done; next is Phase 1 (upstream oracle runners + adversarial corpus).

## Safety

- Never commit real secrets or real dotenv files; fixtures must be synthetic.
- Reports and diagnostics must never leak raw values by default, and terminal control characters must be sanitized before output.
