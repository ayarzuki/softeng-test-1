# Smart Inventory - End-to-End API Integration Test
$BaseUrl = "http://localhost:8080/api"
$passed = 0; $failed = 0; $total = 0

function Invoke-API {
    param([string]$Method, [string]$Url, [string]$Body = $null)
    try {
        $params = @{ Uri = $Url; Method = $Method; ContentType = "application/json"; ErrorAction = "SilentlyContinue"; UseBasicParsing = $true }
        if ($Body) { $params.Body = [System.Text.Encoding]::UTF8.GetBytes($Body) }
        $resp = Invoke-WebRequest @params
        return @{ StatusCode = $resp.StatusCode; Data = ($resp.Content | ConvertFrom-Json) }
    } catch {
        $code = 0; if ($_.Exception.Response) { $code = [int]$_.Exception.Response.StatusCode }
        return @{ StatusCode = $code; Data = $null }
    }
}

function Assert-Test {
    param([string]$Name, [bool]$Condition, $r=$null)
    $script:total++
    if ($Condition) { Write-Host "  [PASS] $Name" -ForegroundColor Green; $script:passed++ }
    else { 
        Write-Host "  [FAIL] $Name" -ForegroundColor Red
        if ($r) { Write-Host "         Debug: Status=$($r.StatusCode) Data=$($r.Data | ConvertTo-Json -Compress)" -ForegroundColor Gray }
        $script:failed++ 
    }
}

$rand = Get-Random
$sku1 = "LAP-$rand"; $sku2 = "MOU-$rand"; $sku3 = "KEY-$rand"

Write-Host "=== PHASE 1: INVENTORY CRUD ===" -ForegroundColor Cyan
$r = Invoke-API -Method POST -Url "$BaseUrl/inventory" -Body "{`"name`":`"Item A`",`"sku`":`"$sku1`",`"customer`":`"C1`"}"
$itemAId = $r.Data.data.id
Assert-Test "Create Item A" ($r.StatusCode -eq 201) $r

$r = Invoke-API -Method POST -Url "$BaseUrl/inventory" -Body "{`"name`":`"Item B`",`"sku`":`"$sku2`",`"customer`":`"C2`"}"
$itemBId = $r.Data.data.id
Assert-Test "Create Item B" ($r.StatusCode -eq 201) $r

$r = Invoke-API -Method POST -Url "$BaseUrl/inventory" -Body "{`"name`":`"Item C`",`"sku`":`"$sku3`",`"customer`":`"C1`"}"
$itemCId = $r.Data.data.id
Assert-Test "Create Item C" ($r.StatusCode -eq 201) $r

$r = Invoke-API -Method GET -Url "$BaseUrl/inventory"
Assert-Test "List inventory" ($r.Data.data.Count -ge 3) $r

$r = Invoke-API -Method PUT -Url "$BaseUrl/inventory/$itemAId/adjust" -Body '{"quantity":50,"reason":"init"}'
Assert-Test "Adjust stock to 50" ($r.Data.data.physical_stock -eq 50) $r

Write-Host "`n=== PHASE 2: STOCK IN ===" -ForegroundColor Cyan
$r = Invoke-API -Method POST -Url "$BaseUrl/stock-in" -Body "{`"inventory_id`":`"$itemBId`",`"quantity`":100,`"notes`":`"PO`"}"
$si1Id = $r.Data.data.id
Assert-Test "Create Stock In" ($r.Data.data.status -eq "CREATED") $r

$r = Invoke-API -Method PUT -Url "$BaseUrl/stock-in/$si1Id/progress" -Body '{}'
$r = Invoke-API -Method PUT -Url "$BaseUrl/stock-in/$si1Id/done" -Body '{}'
$r = Invoke-API -Method GET -Url "$BaseUrl/inventory/$itemBId"
Assert-Test "Stock added (physical=100)" ($r.Data.data.physical_stock -eq 100) $r

Write-Host "`n=== PHASE 3: STOCK OUT ===" -ForegroundColor Cyan
$r = Invoke-API -Method POST -Url "$BaseUrl/stock-out" -Body "{`"inventory_id`":`"$itemAId`",`"quantity`":30,`"notes`":`"SO`"}"
$so1Id = $r.Data.data.id
Assert-Test "Create Stock Out DRAFT" ($r.Data.data.status -eq "DRAFT") $r

$r = Invoke-API -Method GET -Url "$BaseUrl/inventory/$itemAId"
Assert-Test "Stock reserved (avail=20)" ($r.Data.data.available_stock -eq 20) $r

$r = Invoke-API -Method PUT -Url "$BaseUrl/stock-out/$so1Id/progress" -Body '{}'
$r = Invoke-API -Method PUT -Url "$BaseUrl/stock-out/$so1Id/done" -Body '{}'
$r = Invoke-API -Method GET -Url "$BaseUrl/inventory/$itemAId"
Assert-Test "Stock deducted (physical=20, avail=20)" ($r.Data.data.physical_stock -eq 20 -and $r.Data.data.available_stock -eq 20) $r

Write-Host "`n=== PHASE 4: REPORTS ===" -ForegroundColor Cyan
$r = Invoke-API -Method GET -Url "$BaseUrl/reports/stock-in"
Assert-Test "Stock In Report" ($r.Data.data.Count -ge 1) $r

$r = Invoke-API -Method GET -Url "$BaseUrl/reports/stock-out"
Assert-Test "Stock Out Report" ($r.Data.data.Count -ge 1) $r

Write-Host "`n============================================" -ForegroundColor Yellow
Write-Host "  Passed: $passed / Failed: $failed"
Write-Host "============================================`n" -ForegroundColor Yellow
if ($failed -gt 0) { exit 1 } else { exit 0 }
