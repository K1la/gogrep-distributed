# PowerShell script to start a distributed grep cluster
# This script starts 1 coordinator and 3 servers

Write-Host "Starting distributed grep cluster..." -ForegroundColor Green

# Start coordinator
Write-Host "Starting coordinator on localhost:8080..." -ForegroundColor Yellow
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/coordinator" -WindowStyle Minimized

# Wait a bit for coordinator to start
Start-Sleep -Seconds 2

# Start servers
Write-Host "Starting server-1 on localhost:8081..." -ForegroundColor Yellow
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/server", "-id", "server-1", "-address", "localhost:8081" -WindowStyle Minimized

Write-Host "Starting server-2 on localhost:8082..." -ForegroundColor Yellow
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/server", "-id", "server-2", "-address", "localhost:8082" -WindowStyle Minimized

Write-Host "Starting server-3 on localhost:8083..." -ForegroundColor Yellow
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/server", "-id", "server-3", "-address", "localhost:8083" -WindowStyle Minimized

# Wait for servers to register
Write-Host "Waiting for servers to register..." -ForegroundColor Yellow
Start-Sleep -Seconds 3

Write-Host "Cluster started! You can now run distributed grep commands." -ForegroundColor Green
Write-Host ""
Write-Host "Example usage:"
Write-Host "go run ./cmd/distributed-grep -i hello sample.txt"
Write-Host "go run ./cmd/distributed-grep -n -C 1 error sample.txt"
Write-Host ""
Write-Host "To stop the cluster, close all terminal windows or press Ctrl+C in each one."
