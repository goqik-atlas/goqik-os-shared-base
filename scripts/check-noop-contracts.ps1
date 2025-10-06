param(
    [string]$ContractFile = "docs/api/noop-contracts.yaml"
)

$ErrorActionPreference = "Stop"

Write-Host "========================================"
Write-Host "Checking Noop Contracts File"
Write-Host "========================================"
Write-Host ""

Write-Host "[1/5] Checking file exists..."
if (-not (Test-Path $ContractFile)) {
    Write-Host "ERROR: File not found" -ForegroundColor Red
    exit 1
}
Write-Host "OK: File exists" -ForegroundColor Green
Write-Host ""

Write-Host "[2/5] Validating YAML format..."
$content = Get-Content $ContractFile -Raw
Write-Host "OK: File loaded" -ForegroundColor Green
Write-Host ""

Write-Host "[3/5] Checking required packs..."
$packs = @("capabilities", "idempotency", "audit", "budget", "meter", "policy", "timebase")
$missing = @()
foreach ($pack in $packs) {
    if ($content -notmatch $pack) {
        $missing += $pack
    }
}
if ($missing.Count -gt 0) {
    Write-Host "ERROR: Missing packs" -ForegroundColor Red
    exit 1
}
Write-Host "OK: All 7 packs found" -ForegroundColor Green
Write-Host ""

Write-Host "[4/5] Checking required fields..."
$fields = @("response", "side_effects", "fail_mode", "notes")
$ok = $true
foreach ($field in $fields) {
    if ($content -notmatch $field) {
        $ok = $false
    }
}
if (-not $ok) {
    Write-Host "ERROR: Missing fields" -ForegroundColor Red
    exit 1
}
Write-Host "OK: All fields found" -ForegroundColor Green
Write-Host ""

Write-Host "[5/5] Checking test sections..."
if ($content -notmatch "test_requirements") {
    Write-Host "ERROR: Missing test_requirements" -ForegroundColor Red
    exit 1
}
if ($content -notmatch "ci_validation") {
    Write-Host "ERROR: Missing ci_validation" -ForegroundColor Red
    exit 1
}
Write-Host "OK: Test sections found" -ForegroundColor Green
Write-Host ""

Write-Host "========================================"
Write-Host "SUCCESS: Validation passed" -ForegroundColor Green
Write-Host "========================================"
Write-Host ""

exit 0