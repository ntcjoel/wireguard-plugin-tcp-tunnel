#!/bin/bash
set -e

DIR="/home/sq/.openclaw/workspace/wg-tcp-tunnel"
cd "$DIR"

echo "Building Linux amd64..."
GOOS=linux GOARCH=amd64 go build -o bin/linux/wg-tcp-server ./cmd/server
GOOS=linux GOARCH=amd64 go build -o bin/linux/wg-tcp-client ./cmd/client

echo "Building Windows amd64..."
GOOS=windows GOARCH=amd64 go build -o bin/windows/wg-tcp-server.exe ./cmd/server
GOOS=windows GOARCH=amd64 go build -o bin/windows/wg-tcp-client.exe ./cmd/client

echo "Archiving..."
cd bin
tar -czvf ../wg-tcp-tunnel-binaries.tar.gz linux windows
echo "Done."
