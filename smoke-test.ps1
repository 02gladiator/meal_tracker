Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

function Step([string]$text) {
    Write-Host ""
    Write-Host "==> $text" -ForegroundColor Cyan
}

function Assert-StatusCode([string]$url, [int]$expected = 200) {
    $resp = Invoke-WebRequest -Uri $url -Method Get -TimeoutSec 20
    if ($resp.StatusCode -ne $expected) {
        throw "Expected $expected from $url, got $($resp.StatusCode)"
    }
    Write-Host "OK $url -> $($resp.StatusCode)" -ForegroundColor Green
}

Step "Checking Docker availability"
docker info | Out-Null

Step "Starting stack (docker compose up -d --build)"
docker compose up -d --build | Out-Host

Step "Waiting for containers"
Start-Sleep -Seconds 8
docker compose ps | Out-Host

Step "Health checks"
Assert-StatusCode "http://localhost:8080/health"
Assert-StatusCode "http://localhost:8081/health"
Assert-StatusCode "http://localhost:8082/health"
Assert-StatusCode "http://localhost:8083/health"
Assert-StatusCode "http://localhost:8084/health"

Step "Auth register/login"
$email = "demo+$([Guid]::NewGuid().ToString('N').Substring(0,8))@example.com"
$password = "123456"

$registerBody = @{
    email = $email
    password = $password
    name = "Demo"
} | ConvertTo-Json

Invoke-RestMethod -Method Post -Uri "http://localhost:8080/auth/register" -ContentType "application/json" -Body $registerBody | Out-Null

$loginBody = @{
    email = $email
    password = $password
} | ConvertTo-Json

$login = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/auth/login" -ContentType "application/json" -Body $loginBody
$token = $login.token
if ([string]::IsNullOrWhiteSpace($token)) {
    throw "JWT token is empty"
}
$authHeaders = @{ Authorization = "Bearer $token" }
Write-Host "Token received" -ForegroundColor Green

Step "Catalog product create + cache smoke"
$productBody = @{
    name = "Chicken Breast"
    category = "meat"
    calories_100g = 165
    protein_100g = 31
    fat_100g = 3.6
    carbs_100g = 0
} | ConvertTo-Json

$product = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/products" -ContentType "application/json" -Body $productBody
$productId = $product.id
if ([string]::IsNullOrWhiteSpace($productId)) {
    throw "Product ID is empty"
}

Invoke-RestMethod -Method Get -Uri "http://localhost:8080/products/$productId" | Out-Null
Invoke-RestMethod -Method Get -Uri "http://localhost:8080/products/$productId" | Out-Null
Write-Host "Product GET x2 done: $productId" -ForegroundColor Green

Step "Checking Redis key"
$redisKeys = docker exec meal_redis redis-cli KEYS "catalog:product:id:*"
if (-not $redisKeys) {
    Write-Warning "No redis keys found. Cache may still be warming up."
} else {
    Write-Host "Redis keys:" -ForegroundColor Green
    $redisKeys | Out-Host
}

Step "Kafka EDA flow (meal_created, goal_updated, meal_item_added)"
$today = (Get-Date).ToString("yyyy-MM-dd")
$mealBody = @{
    date = $today
    type = "lunch"
} | ConvertTo-Json

$meal = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/meals" -Headers $authHeaders -ContentType "application/json" -Body $mealBody
$mealId = [string]$meal.id
if ([string]::IsNullOrWhiteSpace($mealId)) {
    throw "Meal ID is empty"
}

$goalBody = @{
    daily_calories = 2200
    daily_protein = 140
    daily_fat = 70
    daily_carbs = 250
} | ConvertTo-Json
Invoke-RestMethod -Method Put -Uri "http://localhost:8080/goals" -Headers $authHeaders -ContentType "application/json" -Body $goalBody | Out-Null

$itemBody = @{
    product_id = $productId
    grams = 150
} | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri "http://localhost:8080/meals/$mealId/items" -Headers $authHeaders -ContentType "application/json" -Body $itemBody | Out-Null

Start-Sleep -Seconds 2
$eventStatus = Invoke-RestMethod -Method Get -Uri "http://localhost:8080/analytics/events/status"
Write-Host "Events status:" -ForegroundColor Green
$eventStatus | ConvertTo-Json -Depth 6 | Out-Host

Step "Rate limiter check"
$statusMap = @{}
1..130 | ForEach-Object {
    try {
        $resp = Invoke-WebRequest -Uri "http://localhost:8080/products/$productId" -Method Get -TimeoutSec 10
        $code = [string]$resp.StatusCode
    } catch {
        if ($_.Exception.Response -and $_.Exception.Response.StatusCode) {
            $code = [string]([int]$_.Exception.Response.StatusCode)
        } else {
            $code = "error"
        }
    }

    if (-not $statusMap.ContainsKey($code)) {
        $statusMap[$code] = 0
    }
    $statusMap[$code]++
}
Write-Host "Rate limiter results (status -> count):" -ForegroundColor Green
$statusMap.GetEnumerator() | Sort-Object Name | Format-Table -AutoSize | Out-Host

Step "Metrics endpoint check"
$metrics = Invoke-WebRequest -Uri "http://localhost:8080/metrics" -Method Get -TimeoutSec 20
if ($metrics.StatusCode -ne 200) {
    throw "/metrics is not available"
}
($metrics.Content -split "`n" | Select-Object -First 20) | Out-Host

Step "Monitoring URLs"
Write-Host "Prometheus: http://localhost:9090" -ForegroundColor Yellow
Write-Host "Grafana:    http://localhost:3000 (admin/admin)" -ForegroundColor Yellow

Write-Host ""
Write-Host "Smoke test completed successfully." -ForegroundColor Green
