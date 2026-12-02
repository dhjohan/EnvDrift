<#
.SYNOPSIS
  Unified static verification gate for EnvDrift (Windows PowerShell).
.DESCRIPTION
  Runs gofmt (format), go vet (static analysis / type-check), go build (compile),
  and go test (unit tests + the architecture boundary import-guard), failing fast
  at the first error. Stdlib Go toolchain only: no external tools or dependencies.
#>
Set-Location (Split-Path -Parent $PSScriptRoot)

function Fail([string]$step) {
    Write-Host "CHECK FAILED: $step" -ForegroundColor Red
    exit 1
}

Write-Host "check: gofmt (format)" -ForegroundColor Cyan
$dirty = & gofmt -l .
if ($LASTEXITCODE -ne 0) { Fail "gofmt could not run" }
if ($dirty) {
    Write-Host ($dirty -join "`n")
    Fail "gofmt lists unformatted files; run 'gofmt -w .'"
}

Write-Host "check: go vet (static analysis / type-check)" -ForegroundColor Cyan
& go vet ./...
if ($LASTEXITCODE -ne 0) { Fail "go vet ./..." }

Write-Host "check: go build (compile)" -ForegroundColor Cyan
& go build ./...
if ($LASTEXITCODE -ne 0) { Fail "go build ./..." }

Write-Host "check: go test (unit + architecture boundary guard)" -ForegroundColor Cyan
& go test ./...
if ($LASTEXITCODE -ne 0) { Fail "go test ./..." }

Write-Host "CHECK OK: fmt, vet, build, and tests all pass" -ForegroundColor Green
exit 0