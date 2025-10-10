param([string]$AbiFile = "docs/api/abi-v1.yaml")

$ErrorCount = 0
Import-Module powershell-yaml
$abi = ConvertFrom-Yaml (Get-Content $AbiFile -Raw) -Ordered

Write-Host "`n========================================"
Write-Host "Q-OS ABI Validation"
Write-Host "========================================`n"

Write-Host "Check 1: Basic Info"
Write-Host "  openapi: $($abi.openapi)" -ForegroundColor $(if($abi.openapi -eq "3.1.0"){"Green"}else{"Red"})
Write-Host "  x-qapi-profile: $($abi.info.'x-qapi-profile')" -ForegroundColor $(if($abi.info.'x-qapi-profile' -eq "3.3"){"Green"}else{"Red"})
if ($abi.openapi -ne "3.1.0") { $ErrorCount++ }
if ($abi.info.'x-qapi-profile' -ne "3.3") { $ErrorCount++ }

Write-Host "`nCheck 2: Required Headers"
$h = $abi.components.headers
Write-Host "  X-QAPI-Version: $(if($h['X-QAPI-Version']){'OK'}else{'MISSING'})" -ForegroundColor $(if($h['X-QAPI-Version']){"Green"}else{"Red"})
Write-Host "  X-Request-ID: $(if($h['X-Request-ID']){'OK'}else{'MISSING'})" -ForegroundColor $(if($h['X-Request-ID']){"Green"}else{"Red"})
Write-Host "  X-Trace-ID: $(if($h['X-Trace-ID']){'OK'}else{'MISSING'})" -ForegroundColor $(if($h['X-Trace-ID']){"Green"}else{"Red"})
Write-Host "  X-Tenant-ID: $(if($h['X-Tenant-ID']){'OK'}else{'MISSING'})" -ForegroundColor $(if($h['X-Tenant-ID']){"Green"}else{"Red"})
if (!$h['X-QAPI-Version']) { $ErrorCount++ }
if (!$h['X-Request-ID']) { $ErrorCount++ }
if (!$h['X-Trace-ID']) { $ErrorCount++ }
if (!$h['X-Tenant-ID']) { $ErrorCount++ }

Write-Host "`nCheck 3: POST Endpoints"
$postCount = ($abi.paths.Keys | Where-Object { $abi.paths[$_].post }).Count
Write-Host "  Found $postCount POST endpoints"
$abi.paths.Keys | Where-Object { $abi.paths[$_].post } | ForEach-Object {
    $status = $abi.paths[$_].post.'x-qapi-write'.status
    Write-Host "  POST $_ : $status" -ForegroundColor $(if($status -eq "disabled"){"Green"}else{"Red"})
    if ($status -ne "disabled") { $ErrorCount++ }
}

Write-Host "`nCheck 4: GET Endpoints"
$getCount = ($abi.paths.Keys | Where-Object { $abi.paths[$_].get }).Count
Write-Host "  Found $getCount GET endpoints"

Write-Host "`n========================================"
if ($ErrorCount -eq 0) {
    Write-Host "SUCCESS! POST: $postCount | GET: $getCount" -ForegroundColor Green
} else {
    Write-Host "FAILED: $ErrorCount errors" -ForegroundColor Red
}
Write-Host "========================================`n"

exit $ErrorCount