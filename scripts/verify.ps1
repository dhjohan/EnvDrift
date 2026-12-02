<#
.SYNOPSIS
  End-to-end verification gate (Windows PowerShell).
.DESCRIPTION
  Builds the real envdrift binary and runs it against representative inputs,
  asserting exit codes and output. CHECK_COMMAND (make check / scripts/check.ps1)
  is necessary but not sufficient; VERIFY_COMMAND proves the shipped CLI actually
  works end to end with concrete, observable proof. Covers the exit-code
  precedence ladder (2->3->1->4->0), all four reader profiles, redaction, and
  atomic --out writing, and surfaces panic/crash traces as failures.
  Each probe corresponds to a row in docs/feature-map.md.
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

function Prove([string]$name, [int]$want, [string]$expect, [string]$forbid, [string[]]$cmdargs) {
    $out = & $bin $cmdargs 2>&1 | Out-String
    $code = $LASTEXITCODE
    $ok = ($code -eq $want)
    if ($expect -and ($out -notlike "*$expect*")) { $ok = $false }
    if ($forbid  -and ($out -like    "*$forbid*"))  { $ok = $false }
    $crashed = $out -match 'panic:|goroutine \d+ \['
    if ($crashed) { $ok = $false }
    if ($ok) {
        Pass "$name (exit $code)"
    } else {
        Fail "$name (exit $code, want $want)"
        if ($expect)  { Write-Host "  expected: $expect" }
        if ($forbid)  { Write-Host "  forbidden: $forbid" }
        if ($crashed) { Write-Host "  UNEXPECTED panic/crash trace in output" }
        Write-Host $out
    }
}

try {
    $clean   = Join-Path $work "clean.env";     [System.IO.File]::WriteAllText($clean,   "A=1`n")
    $drift   = Join-Path $work "drift.env";     [System.IO.File]::WriteAllText($drift,   'A=${VAR:-default}' + "`n")
    $base    = Join-Path $work "base.json";     [System.IO.File]::WriteAllText($base,    '{"VAR":"base-var"}')
    $bad     = Join-Path $work "bad.env";       [System.IO.File]::WriteAllBytes($bad,     [byte[]]@(65,61,255,10))
    $rej     = Join-Path $work "rej.env";       [System.IO.File]::WriteAllText($rej,     "A B=1`n")
    $sec     = Join-Path $work "sec.env";       [System.IO.File]::WriteAllText($sec,     'SECRET=${VAR:-s3cr3t-TOK}' + "`n")
    $secbase = Join-Path $work "secbase.json";  [System.IO.File]::WriteAllText($secbase, '{"VAR":"baseval"}')

    Prove "version prints its version"        0 "envdrift version" "" @("version")
    Prove "profiles lists all four"           0 "python-dotenv"    "" @("profiles")
    Prove "clean comparison exits 0"          0 ""                 "" @("check", $clean, "--profiles", "docker-cli,compose")
    Prove "value drift exits 1"               1 "ENV_VALUE_DRIFT"  "" @("check", $drift, "--base-env", $base, "--profiles", "docker-cli,compose")
    Prove "incomplete analysis exits 3"       3 "ENV_ANALYSIS_INCOMPLETE" "" @("check", $bad, "--format", "json")
    Prove "config error exits 2"              2 ""                 "" @("check", $clean, "--profiles", "docker-cli", "--max-bytes", "0")
    Prove "universal rejection exits 4"        4 ""                 "" @("check", $rej, "--profiles", "docker-cli,compose")
    Prove "all four profiles compare clean"   0 ""                 "" @("check", $clean, "--profiles", "docker-cli,compose,node-dotenv,python-dotenv")
    Prove "redaction hides secret by default"  1 "string(len="      "s3cr3t-TOK" @("check", $sec, "--base-env", $secbase, "--profiles", "docker-cli,compose")
    Prove "show-values reveals secret"        1 "s3cr3t-TOK"       "" @("check", $sec, "--base-env", $secbase, "--profiles", "docker-cli,compose", "--show-values")

    $outReport = Join-Path $work "report.json"
    $oout = & $bin check $clean --out $outReport --format json 2>&1 | Out-String
    $ocode = $LASTEXITCODE
    $ook = ($ocode -eq 0) -and ($oout.Trim().Length -eq 0) -and (Test-Path $outReport) -and ((Get-Content $outReport -Raw) -match 'schemaVersion')
    if ($ook) { Pass "out writes report file and keeps stdout empty (exit 0)" }
    else {
        Fail "out write probe (exit $ocode; file exists: $(Test-Path $outReport); stdout empty: $($oout.Trim().Length -eq 0))"
        Write-Host $oout
    }

    $json = & $bin check $bad --format json 2>&1 | Out-String
    $jcode = $LASTEXITCODE
    $jparsed = $true
    try { $null = ConvertFrom-Json $json } catch { $jparsed = $false }
    if (($jcode -eq 3) -and $jparsed) { Pass "json output is valid (exit 3, parses)" }
    else { Fail "json validity (exit $jcode, parses=$jparsed)"; Write-Host $json }
} finally {
    Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}

if ($fail -ne 0) { exit 1 }
Write-Host "verify: all end-to-end probes passed" -ForegroundColor Green
exit 0