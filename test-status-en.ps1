# Test server status

Write-Host "Checking server status..." -ForegroundColor Yellow

# Check coordinator
try {
    $response = Invoke-RestMethod -Uri "http://localhost:8080/servers" -Method Get
    Write-Host "Coordinator available. Servers:" -ForegroundColor Green
    $response | ForEach-Object { Write-Host "  - $($_.id): $($_.status) (load: $($_.load))" -ForegroundColor Cyan }
} catch {
    Write-Host "Coordinator unavailable: $($_.Exception.Message)" -ForegroundColor Red
}

# Check individual servers
$servers = @("localhost:8081", "localhost:8082", "localhost:8083")
foreach ($server in $servers) {
    try {
        $response = Invoke-RestMethod -Uri "http://$server/health" -Method Get
        Write-Host "Server $server : $($response.status) (load: $($response.load))" -ForegroundColor Green
    } catch {
        Write-Host "Server $server unavailable: $($_.Exception.Message)" -ForegroundColor Red
    }
}
