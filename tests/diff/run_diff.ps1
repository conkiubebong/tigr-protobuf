# Differential test of tigr-protobuf against Rust prost and Go google.golang.org/protobuf.
#
#   powershell -NoProfile -ExecutionPolicy Bypass -File tests\diff\run_diff.ps1
#
# Steps: gen.tg writes work\cases.txt, raw.txt, utf8.txt; diff_rs (prost) and the Go program encode and
# decode the same cases and decide accept/reject on the raw inputs; check.tg compares everything with
# tigr-protobuf and prints SUMMARY lines. Exit status is 1 if a category other than the informational
# `*-deepgroups` ones has a mismatch.
#
# Environment overrides (defaults are this workspace's layout):
#   DAOMAI            path of daomai (default: daomai on PATH, else the v0.2.4 release payload)
#   TIGR_BINFORMAT    folder of the tigr-binformat checkout (default: ..\tigr-binformat beside this repository)
#   RUSTUP_HOME, CARGO_HOME, CARGO   Rust toolchain; MINGW_BIN  folder with gcc for the windows-gnu target
$ErrorActionPreference = 'Stop'
$here = $PSScriptRoot
$repo = (Resolve-Path (Join-Path $here '..\..')).Path
$binformat = if ($env:TIGR_BINFORMAT) { $env:TIGR_BINFORMAT } else { (Resolve-Path (Join-Path $repo '..\tigr-binformat')).Path }
$daomai = $env:DAOMAI
if (-not $daomai) {
    $cmd = Get-Command daomai -ErrorAction SilentlyContinue
    if ($cmd) { $daomai = $cmd.Source } else { $daomai = 'e:\github\Tigr\work\release\v0.2.4\payload\daomai.exe' }
}
if (-not $env:RUSTUP_HOME) { $env:RUSTUP_HOME = 'e:\github\Tigr\work\rust\rustup' }
if (-not $env:CARGO_HOME) { $env:CARGO_HOME = 'e:\github\Tigr\work\rust\cargo' }
$cargo = if ($env:CARGO) { $env:CARGO } else { Join-Path $env:CARGO_HOME 'bin\cargo.exe' }
$mingw = if ($env:MINGW_BIN) { $env:MINGW_BIN } else { 'E:\github\stream_version_2_AI\.toolchain\mingw\bin' }
if (Test-Path $mingw) { $env:PATH = "$mingw;$(Join-Path $env:CARGO_HOME 'bin');$env:PATH" }

$work = Join-Path $here 'work'
New-Item -ItemType Directory -Force $work | Out-Null
$paths = @('--path', $repo, '--path', $binformat)

Write-Host '== generate'
& $daomai run @paths (Join-Path $here 'gen.tg') $work
if ($LASTEXITCODE -ne 0) { throw 'gen.tg failed' }

Write-Host '== prost'
Push-Location (Join-Path $here 'rust')
try {
    & $cargo build --release --quiet
    if ($LASTEXITCODE -ne 0) { throw 'cargo build failed' }
    & (Join-Path (Get-Location) 'target\release\diff_rs.exe') $work
    if ($LASTEXITCODE -ne 0) { throw 'diff_rs failed' }
} finally { Pop-Location }

Write-Host '== go protobuf'
Push-Location (Join-Path $here 'go')
try {
    go run . $work
    if ($LASTEXITCODE -ne 0) { throw 'go harness failed' }
} finally { Pop-Location }

Write-Host '== check'
& $daomai run @paths (Join-Path $here 'check.tg') $work
exit $LASTEXITCODE
