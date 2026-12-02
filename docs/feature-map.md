# Feature map & observable proof

Index of EnvDrift's externally reachable entry points, the observable behavior each
must satisfy (proof criteria), and the `scripts/verify` probe that asserts it against
the **compiled binary**. The frozen behavioral contract — value states, finding IDs,
exit-code precedence — lives in [behavior.md](behavior.md); this maps entry points to
their *executable* proof rather than restating the contract.

Run them all: `make verify` (Unix) or `scripts/verify.ps1` (Windows).

| Entry point | Observable proof criteria | Verify probe |
|---|---|---|
| `envdrift version` | exit `0`; prints `envdrift version` | `version prints its version` |
| `envdrift profiles` | exit `0`; lists `docker-cli`, `compose`, `node-dotenv`, `python-dotenv` | `profiles lists all four` |
| `envdrift check <file\|->` (clean) | exit `0`; deterministic report | `clean comparison exits 0` |
| `check` with base-env value drift | exit `1`; finding `ENV_VALUE_DRIFT` | `value drift exits 1` |
| `check` invalid UTF-8 | exit `3`; `ENV_ANALYSIS_INCOMPLETE` | `incomplete analysis exits 3` |
| `check` config error (`--max-bytes 0`) | exit `2` | `config error exits 2` |
| `check` universal rejection | exit `4` | `universal rejection exits 4` |
| `check --profiles <all four>` | all four adapters wired; exit `0` | `all four profiles compare clean` |
| `check` default redaction | no raw value; `string(len=…)` | `redaction hides secret by default` |
| `check --show-values` | reveals the concrete value | `show-values reveals secret` |
| `check --out FILE --format json` | exit `0`; file contains `schemaVersion`; stdout empty | `out writes report file and keeps stdout empty` |
| `check … --format json` | output parses as JSON | `json output is valid` |

Keep this in sync with the `scripts/verify.*` probes: a stale claim surfaces when its
probe fails (the probes run against the real binary on every PR via the informational
`verify` CI job).