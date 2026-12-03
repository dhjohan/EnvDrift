# Upstream refresh runbook

Use this when the **Pin watch** workflow reports that a certified pin in
`profiles/manifest.json` is behind the latest upstream release, or when you want
to move a pin deliberately. Never bump a pin automatically and never merge a pin
bump without this runbook — the certified behavior is the product.

## Before touching anything

1. Read the Pin watch issue: which profile, pinned vs. latest, and the upstream
   changelog between the two releases.
2. Decide: is the bump **required** (security fix, broken behavior) or merely
   **desirable**? Desirable bumps can wait for a planned release.
3. Skim the upstream diff for behavior changes in the exact API/options the
   profile certifies (see `api` and `options` in the manifest). New defaults,
   changed error recovery, or changed interpolation semantics are red flags that
   need explicit review.

## The bump (one PR)

1. Update `profiles/manifest.json`: `upstream.release`, `upstream.commit`
   (the tag's commit SHA), and `license` if it changed.
2. Update the Go module pin in `go.mod`/`go.sum` (`docker/cli`, `compose-go`),
   and the oracle lockfiles for the ported profiles
   (`oracle/node/package-lock.json` for npm, `oracle/python/requirements.txt`
   hash pin for pip).
3. Re-provision the oracles and regenerate goldens **from the pinned upstream
   runners only**:

   ```sh
   python oracle/run_all.py --setup --write
   python oracle/gen_public.py
   python oracle/run_all.py --check
   ```

4. Review **every** changed golden outcome line by line. Each change must be
   explainable as upstream behavior, never "made sensible". Permanent xfails are
   forbidden; if behavior changed, the corpus expectations change with it and the
   change is documented in the PR description.
5. Update `docs/profiles.md` (pin table, known limitations) and
   `THIRD_PARTY_NOTICES.md` (module versions/licenses).
6. Run the full gates: `scripts/check.ps1` (or `make check`), then **both**
   `scripts/verify.sh` and `scripts/verify.ps1`. Add or adjust
   `fixtures/cases/` entries when the new version parses a construct
   differently.
7. Open the PR with the golden-diff summary attached. All 11 required checks must
   pass, including the three `oracle` jobs on Linux/macOS/Windows.
8. Tag the release (`vX.Y.Z`) from the green merge commit so
   `.github/workflows/release.yml` publishes the new binaries.

## Rollback

If the bump misbehaves after release: revert the manifest + lockfile commit,
re-run the oracle regeneration, merge, and tag a new patch release. The old tag
stays published for users who pinned it.
