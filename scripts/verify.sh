#!/bin/sh
# EnvDrift end-to-end verification gate (POSIX).
# Builds the real envdrift binary and runs it against representative inputs,
# asserting exit codes and output. CHECK_COMMAND (make check / scripts/check.ps1)
# is necessary but not sufficient; VERIFY_COMMAND proves the shipped CLI actually
# works end to end with concrete, observable proof.
# Notes: deliberately no `set -e`; probes intentionally drive non-zero exit codes,
# which we capture via $? and compare. Only the build step fails hard.
cd "$(git rev-parse --show-toplevel)" || exit 1

BIN=bin/envdrift
echo "verify: building $BIN"
if ! go build -o "$BIN" ./cmd/envdrift; then
  echo "verify FAIL: go build"
  exit 1
fi

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
printf 'A=1\n' > "$WORK/clean.env"
printf 'A=${VAR:-default}\n' > "$WORK/drift.env"
printf '{"VAR":"base-var"}' > "$WORK/base.json"
printf 'A=\377\n' > "$WORK/bad.env"

fail=0
probe() {
  name="$1"; want="$2"; expect="$3"; shift 3
  out=$("$BIN" "$@" 2>&1)
  code=$?
  ok=1
  [ "$code" = "$want" ] || ok=0
  if [ -n "$expect" ]; then printf '%s' "$out" | grep -q "$expect" || ok=0; fi
  if [ "$ok" = 1 ]; then
    echo "verify PASS: $name (exit $code)"
  else
    echo "verify FAIL: $name (exit $code, want $want)"
    if [ -n "$expect" ]; then echo "expected substring: $expect"; fi
    echo "$out"
    fail=1
  fi
}

probe "version prints its version" 0 "envdrift version" version
probe "profiles lists all four" 0 "python-dotenv" profiles
probe "clean comparison exits 0" 0 "" check "$WORK/clean.env" --profiles docker-cli,compose
probe "value drift exits 1" 1 "ENV_VALUE_DRIFT" check "$WORK/drift.env" --base-env "$WORK/base.json" --profiles docker-cli,compose
probe "incomplete analysis exits 3" 3 "ENV_ANALYSIS_INCOMPLETE" check "$WORK/bad.env" --format json
probe "config error exits 2" 2 "" check "$WORK/clean.env" --profiles docker-cli --max-bytes 0

if [ "$fail" != 0 ]; then
  exit 1
fi
echo "verify: all end-to-end probes passed"