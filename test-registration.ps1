# Test server registration

Write-Host "Testing server registration..." -ForegroundColor Yellow

# Register a test server
$serverInfo = @{
    id = "test-server"
    address = "localhost:9999"
    status = "active"
    last_seen = (Get-Date).ToString("yyyy-MM-ddTHH:mm:ssZ")
    load = 0
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri "http://localhost:8080/register" -Method Post -Body $serverInfo -ContentType "application/json"
    Write-Host "Server registration successful" -ForegroundColor Green
} catch {
    Write-Host "Server registration failed: $($_.Exception.Message)" -ForegroundColor Red
}

# Check servers again
try {
    $response = Invoke-RestMethod -Uri "http://localhost:8080/servers" -Method Get
    Write-Host "Current servers:" -ForegroundColor Green
    $response | ForEach-Object { Write-Host "  - $($_.id): $($_.status) (load: $($_.load))" -ForegroundColor Cyan }
} catch {
    Write-Host "Failed to get servers: $($_.Exception.Message)" -ForegroundColor Red
}
