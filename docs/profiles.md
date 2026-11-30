# Certified Profiles

EnvDrift v0.1 certifies exactly four reader profiles. Each profile pins one
upstream implementation at an exact release and commit, records the API and
options it represents, its license, and its known limitations. The machine-
readable source of truth is [`profiles/manifest.json`](../profiles/manifest.json);
this document mirrors it for humans.

**Certification rule:** a profile is certified only against its pinned release
and commit. Upgrading an upstream version requires re-running the full
certification suite; there are no unattended certified-profile upgrades.

## Pinned profiles

| Profile ID | Upstream | Release | Commit | License |
|---|---|---|---|---|
| `docker-cli` | [docker/cli](https://github.com/docker/cli) `pkg/kvfile` | v29.10.1 | `c48360f51c53d2029ab6721ad4d012f9e14df846` | Apache-2.0 |
| `compose` | [compose-spec/compose-go](https://github.com/compose-spec/compose-go) `dotenv` (v2 module) | v2.17.0 | `3423c006297ef92ab8629e491aefd888600c68ff` | Apache-2.0 |
| `node-dotenv` | [motdotla/dotenv](https://github.com/motdotla/dotenv) (npm `dotenv`) | v18.0.10 | `7ed8f363671d3d2027b52cdce4b72b0004d0411a` | BSD-2-Clause |
| `python-dotenv` | [theskumar/python-dotenv](https://github.com/theskumar/python-dotenv) (PyPI `python-dotenv`) | v1.2.4 | `a565c2cc41599c48eabc6b7b7f5b826d43c5a6d7` | BSD-3-Clause |

## Represented APIs and options

- **`docker-cli`** — `pkg/kvfile.Parse` / `pkg/kvfile.ParseFromReader` with a
  `lookupFn` that supplies base-environment defaults for valueless keys. This is
  the parser behind the Docker CLI `--env-file` flag (wired through
  `cli/command/container/opts.go` → `opts.ReadKVEnvStrings`). The adapter uses
  the upstream Go code directly.
- **`compose`** — `compose-go/v2/dotenv.ParseWithLookup` (and the byte-oriented
  `UnmarshalBytesWithLookup`), whose `lookupFn` resolves against the base
  environment and previously parsed variables and interpolates `$VAR`,
  `${VAR}`, `${VAR:-default}`, and `$$` escapes. The adapter uses the upstream
  Go code directly.
- **`node-dotenv`** — default `dotenv.parse(src, options)` from `lib/main.js`,
  i.e. the regex parser (`parse` → `parseRegex`). The opt-in fast parser
  (`options.fast = true`) is **excluded** from the certified profile. The
  adapter is a source-faithful, bug-compatible Go port; no Node runtime is used
  at run time.
- **`python-dotenv`** — `dotenv_values(stream, interpolate=True)` from
  `src/dotenv/main.py` (parser in `src/dotenv/parser.py`), where a valueless key
  yields `None`. The adapter is a source-faithful, bug-compatible Go port; no
  Python runtime is used at run time.

## Known limitations (per profile)

See `knownLimitations` in the manifest. Highlights:

- `docker-cli` is line-delimited `KEY[=VALUE]` only: no interpolation, no
  escaping, quotes are literal, invalid UTF-8 or whitespace in a key aborts the
  whole parse, and lines are capped at `bufio.MaxScanTokenSize` (64 KiB).
- `compose` covers library-level parsing only — not Compose YAML resolution,
  per-service precedence, or final `process.env` population. Its interpolation
  behavior intentionally differs from the other profiles; that difference is
  exactly what EnvDrift exposes.
- `node-dotenv` does no interpolation, silently skips invalid lines, and keeps
  the last value on duplicate keys.
- `python-dotenv` can return `None` values, which EnvDrift reports as the
  distinct **null** state; only `dotenv_values(interpolate=True)` is certified.

## What v0.1 does not claim

EnvDrift compares **library-level behavior**, not complete deployment behavior.
It does not reproduce Compose YAML resolution, final `process.env` population,
Docker daemon validation, every Python loading option, or every historical
reader version.

## Oracle rule

Golden semantic outcomes for these profiles are generated only by the pinned
upstream implementations running in isolated oracle runners (Phase 1). They are
never regenerated from EnvDrift itself and never hand-adjusted.
