# Тест статуса серверов

Write-Host "Проверка статуса серверов..." -ForegroundColor Yellow

# Проверяем координатор
try {
    $response = Invoke-RestMethod -Uri "http://localhost:8080/servers" -Method Get
    Write-Host "Координатор доступен. Серверы:" -ForegroundColor Green
    $response | ForEach-Object { Write-Host "  - $($_.id): $($_.status) (нагрузка: $($_.load))" -ForegroundColor Cyan }
} catch {
    Write-Host "Координатор недоступен: $($_.Exception.Message)" -ForegroundColor Red
}

# Проверяем отдельные серверы
$servers = @("localhost:8081", "localhost:8082", "localhost:8083")
foreach ($server in $servers) {
    try {
        $response = Invoke-RestMethod -Uri "http://$server/health" -Method Get
        Write-Host "Сервер $server: $($response.status) (нагрузка: $($response.load))" -ForegroundColor Green
    } catch {
        Write-Host "Сервер $server недоступен: $($_.Exception.Message)" -ForegroundColor Red
    }
}
