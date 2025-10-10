# Check-ABI.ps1
$dir = "core\abi"

Write-Host "--- ABI Validation ---"
Write-Host ""

# Check files
Write-Host "1. Files:"
$files = @("capabilities.go", "audit.go", "usage.go", "policy.go", "errors.go")
foreach ($f in $files) {
    if (Test-Path "$dir\$f") {
        Write-Host "  OK: $f" -ForegroundColor Green
    } else {
        Write-Host "  FAIL: $f" -ForegroundColor Red
    }
}

# Check build
Write-Host ""
Write-Host "2. Build:"
go build "./$dir" 2>&1 | Out-Null
if ($LASTEXITCODE -eq 0) {
    Write-Host "  OK: Compile success" -ForegroundColor Green
} else {
    Write-Host "  FAIL: Compile error" -ForegroundColor Red
    go build "./$dir"
}

# Check vet
Write-Host ""
Write-Host "3. Vet:"
go vet "./$dir" 2>&1 | Out-Null
if ($LASTEXITCODE -eq 0) {
    Write-Host "  OK: No issues" -ForegroundColor Green
} else {
    Write-Host "  FAIL: Issues found" -ForegroundColor Red
    go vet "./$dir"
}

Write-Host ""
Write-Host "--- Done ---"