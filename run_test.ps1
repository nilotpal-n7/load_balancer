Write-Host "🚀 Starting 10 backend servers..."
Start-Process powershell -ArgumentList "python", "test_servers.py"

Start-Sleep -Seconds 2

Write-Host "⚡ Starting Go Load Balancer..."
go run .\cmd\main.go

#powershell -ExecutionPolicy Bypass -File run_test.ps1