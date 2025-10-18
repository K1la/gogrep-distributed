# Start distributed grep system

Write-Host "Starting distributed grep system..." -ForegroundColor Green

# Start coordinator
Write-Host "Starting coordinator..." -ForegroundColor Yellow
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/coordinator" -WindowStyle Hidden
Start-Sleep -Seconds 2

# Start servers
Write-Host "Starting servers..." -ForegroundColor Yellow
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/server", "-id", "server-1", "-address", "localhost:8081" -WindowStyle Hidden
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/server", "-id", "server-2", "-address", "localhost:8082" -WindowStyle Hidden
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/server", "-id", "server-3", "-address", "localhost:8083" -WindowStyle Hidden

# Wait for registration
Write-Host "Waiting for servers to register..." -ForegroundColor Yellow
Start-Sleep -Seconds 5

# Test the system
Write-Host "Testing distributed grep..." -ForegroundColor Yellow
go run ./cmd/distributed-grep -i hello sample.txt

Write-Host "System started successfully!" -ForegroundColor Green
