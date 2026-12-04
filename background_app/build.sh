#!/usr/bin/env sh
# Cross-compiles background_app.exe from Linux/macOS. Requires Go 1.21+.
set -e
cd "$(dirname "$0")"
GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui -s -w" -o background_app.exe .
echo "Built $(pwd)/background_app.exe"
