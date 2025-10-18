# PowerShell script to test distributed grep functionality

Write-Host "Testing distributed grep..." -ForegroundColor Green

# Test 1: Simple search
Write-Host "`nTest 1: Simple search for 'hello'" -ForegroundColor Yellow
go run ./cmd/distributed-grep -i hello sample.txt

# Test 2: Case sensitive search
Write-Host "`nTest 2: Case sensitive search for 'HELLO'" -ForegroundColor Yellow
go run ./cmd/distributed-grep HELLO sample.txt

# Test 3: Search with line numbers and context
Write-Host "`nTest 3: Search with line numbers and context" -ForegroundColor Yellow
go run ./cmd/distributed-grep -n -C 1 -i hello sample.txt

# Test 4: Count only
Write-Host "`nTest 4: Count matches only" -ForegroundColor Yellow
go run ./cmd/distributed-grep -c -i hello sample.txt

# Test 5: Invert search
Write-Host "`nTest 5: Invert search (lines NOT containing 'error')" -ForegroundColor Yellow
go run ./cmd/distributed-grep -v -F error sample.txt

# Test 6: Regular expression
Write-Host "`nTest 6: Regular expression (lines ending with 'a')" -ForegroundColor Yellow
go run ./cmd/distributed-grep "a$" sample.txt

# Test 7: From stdin
Write-Host "`nTest 7: Search from stdin" -ForegroundColor Yellow
Get-Content sample.txt | go run ./cmd/distributed-grep -n -i hello

Write-Host "`nAll tests completed!" -ForegroundColor Green
