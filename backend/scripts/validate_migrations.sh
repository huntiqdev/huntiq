#!/usr/bin/env sh
set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$script_dir/.."

# Keep the workflow entrypoint thin so migration validation uses the same
# Go validator that runs during application startup.
go test ./internal/database -run '^TestMigration' -count=1
