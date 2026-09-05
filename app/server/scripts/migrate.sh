#!/bin/bash
set -e

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$DIR"

echo "Running migrations..."
go run -tags migrate cmd/api/main.go --migrate-only
