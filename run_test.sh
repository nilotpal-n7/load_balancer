#!/bin/bash

echo "🚀 Starting 10 backend servers..."
python3 test_servers.py &
sleep 2

echo "⚡ Starting Go Load Balancer..."
go run ./cmd/main.go


#chmod +x run_test.sh
#./run_test.sh