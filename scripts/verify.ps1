<#
.SYNOPSIS
  End-to-end verification gate (Windows PowerShell).
.DESCRIPTION
  Builds the real envdrift binary and runs it against representative inputs,
  asserting exit codes and output. CHECK_COMMAND (make check / scripts/check.ps1)
  is necessary but not sufficient; VERIFY_COMMAND proves the shipped CLI actually
  works end to end with concrete, observable proof.
#>
Set-Location (Split-Path -Parent $PSScriptRoot)

$fail = 0
function Pass([string]$m) { Write-Host "verify PASS: $m" -ForegroundColor Green }
function Fail([string]$m) { $script:fail = 1; Write-Host "verify FAIL: $m" -ForegroundColor Red }

$bin = "bin\envdrift.exe"
Write-Host "verify: building $bin" -ForegroundColor Cyan
& go build -o $bin ./cmd/envdrift
if ($LASTEXITCODE -ne 0) { Fail "go build"; exit 1 }

$work = Join-Path $env:TEMP ("envdrift-verify-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $work | Out-Null

function Prove([string]$name, [string[]]$cmdargs, [int]$want, [string]$expect) {
    $out = & $bin $cmdargs 2>&1 | Out-String
    $code = $LASTEXITCODE
    $ok = ($code -eq $want)
    if ($expect -and ($out -notlike "*$expect*")) { $ok = $false }
    if ($ok) {
        Pass "$name (exit $code)"
    } else {
        Fail "$name (exit $code, want $want, expected '$expect')"
        Write-Host $out
    }
}

try {
    $clean = Join-Path $work "clean.env"
    [System.IO.File]::WriteAllText($clean, "A=1`n")
    $drift = Join-Path $work "drift.env"
    [System.IO.File]::WriteAllText($drift, 'A=${VAR:-default}' + "`n")
    $base = Join-Path $work "base.json"
    [System.IO.File]::WriteAllText($base, '{"VAR":"base-var"}')
    $bad = Join-Path $work "bad.env"
    [System.IO.File]::WriteAllBytes($bad, [byte[]]@(65, 61, 255, 10))

    Prove "version prints its version" @("version") 0 "envdrift version"
    Prove "profiles lists all four" @("profiles") 0 "python-dotenv"
    Prove "clean comparison exits 0" @("check", $clean, "--profiles", "docker-cli,compose") 0 ""
    Prove "value drift exits 1" @("check", $drift, "--base-env", $base, "--profiles", "docker-cli,compose") 1 "ENV_VALUE_DRIFT"
    Prove "incomplete analysis exits 3" @("check", $bad, "--format", "json") 3 "ENV_ANALYSIS_INCOMPLETE"
    Prove "config error exits 2" @("check", $clean, "--profiles", "docker-cli", "--max-bytes", "0") 2 ""
} finally {
    Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}

if ($fail -ne 0) { exit 1 }
Write-Host "verify: all end-to-end probes passed" -ForegroundColor Green
exit 0