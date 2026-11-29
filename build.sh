#!/bin/sh
# Builds dist/RailScope.exe (Windows, 64 bit). Go needs no extra tools for this.
set -e
cd "$(dirname "$0")"
VERSION=$(git describe --tags --always 2>/dev/null || echo dev)
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H windowsgui -X main.version=$VERSION" -o dist/RailScope.exe ./cmd/railscope
echo "dist/RailScope.exe ($VERSION)"
