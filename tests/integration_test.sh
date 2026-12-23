#!/usr/bin/env bash
set -e
# Quick integration: start server in background and exercise endpoints
DB_PATH=./test.sqlite3 go run ./cmd/server &
PID=$!
sleep 1
curl -s -X POST "http://localhost:8080/keys" -d "label=ci" | jq
kill $PID
