# PowerShell script to benchmark distributed grep vs regular grep

Write-Host "Benchmarking distributed grep vs regular grep..." -ForegroundColor Green

# Create a larger test file
Write-Host "Creating large test file..." -ForegroundColor Yellow
$largeContent = @()
for ($i = 1; $i -le 1000; $i++) {
    $largeContent += "Line $i with some text"
    $largeContent += "Another line $i with different content"
    $largeContent += "Line $i with error message"
    $largeContent += "Normal line $i without special content"
}
$largeContent | Out-File -FilePath "large-sample.txt" -Encoding UTF8

Write-Host "Large test file created with $($largeContent.Count) lines" -ForegroundColor Green

# Test distributed grep
Write-Host "`nTesting distributed grep performance..." -ForegroundColor Yellow
$distributedStart = Get-Date
go run ./cmd/distributed-grep -c error large-sample.txt
$distributedEnd = Get-Date
$distributedTime = ($distributedEnd - $distributedStart).TotalMilliseconds

# Test regular grep
Write-Host "`nTesting regular grep performance..." -ForegroundColor Yellow
$regularStart = Get-Date
go run ./cmd/grep -c error large-sample.txt
$regularEnd = Get-Date
$regularTime = ($regularEnd - $regularStart).TotalMilliseconds

# Compare results
Write-Host "`nPerformance comparison:" -ForegroundColor Green
Write-Host "Distributed grep: $([math]::Round($distributedTime, 2)) ms" -ForegroundColor Cyan
Write-Host "Regular grep: $([math]::Round($regularTime, 2)) ms" -ForegroundColor Cyan

$speedup = $regularTime / $distributedTime
if ($speedup -gt 1) {
    Write-Host "Distributed grep is $([math]::Round($speedup, 2))x faster" -ForegroundColor Green
} else {
    Write-Host "Regular grep is $([math]::Round(1/$speedup, 2))x faster" -ForegroundColor Yellow
}

# Cleanup
Remove-Item "large-sample.txt" -Force
Write-Host "`nBenchmark completed!" -ForegroundColor Green
