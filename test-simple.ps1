# Простой тест распределенной системы grep

Write-Host "=== Тестирование распределенной системы grep ===" -ForegroundColor Green

# Проверяем, что все компоненты компилируются
Write-Host "`n1. Проверка компиляции..." -ForegroundColor Yellow
go build ./cmd/coordinator
go build ./cmd/server  
go build ./cmd/distributed-grep
Write-Host "✓ Все компоненты скомпилированы" -ForegroundColor Green

# Запускаем координатор в фоне
Write-Host "`n2. Запуск координатора..." -ForegroundColor Yellow
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/coordinator" -WindowStyle Hidden
Start-Sleep -Seconds 2

# Запускаем серверы в фоне
Write-Host "`n3. Запуск серверов..." -ForegroundColor Yellow
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/server", "-id", "server-1", "-address", "localhost:8081" -WindowStyle Hidden
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/server", "-id", "server-2", "-address", "localhost:8082" -WindowStyle Hidden
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/server", "-id", "server-3", "-address", "localhost:8083" -WindowStyle Hidden
Start-Sleep -Seconds 3

# Тестируем распределенный grep
Write-Host "`n4. Тестирование распределенного grep..." -ForegroundColor Yellow

Write-Host "`nТест 1: Поиск 'hello' (игнорирование регистра)" -ForegroundColor Cyan
go run ./cmd/distributed-grep -i hello sample.txt

Write-Host "`nТест 2: Поиск с номерами строк" -ForegroundColor Cyan
go run ./cmd/distributed-grep -n -i hello sample.txt

Write-Host "`nТест 3: Подсчет совпадений" -ForegroundColor Cyan
go run ./cmd/distributed-grep -c -i hello sample.txt

Write-Host "`nТест 4: Инвертированный поиск" -ForegroundColor Cyan
go run ./cmd/distributed-grep -v error sample.txt

Write-Host "`n=== Тестирование завершено ===" -ForegroundColor Green
Write-Host "`nДля остановки всех процессов закройте это окно"
