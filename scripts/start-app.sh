#!/usr/bin/env bash
set -euo pipefail

if [[ "$(uname -s)" != "Linux" ]]; then
  printf 'This script must be run on Linux.\n' >&2
  exit 1
fi

if ! command -v go >/dev/null 2>&1; then
  if command -v dnf >/dev/null 2>&1; then
    if [[ "$EUID" -eq 0 ]]; then
      dnf install -y golang
    else
      sudo dnf install -y golang
    fi
  elif command -v apt-get >/dev/null 2>&1; then
    if [[ "$EUID" -eq 0 ]]; then
      apt-get update
      apt-get install -y golang-go
    else
      sudo apt-get update
      sudo apt-get install -y golang-go
    fi
  else
    printf 'Could not find dnf or apt-get to install Go.\n' >&2
    exit 1
  fi
fi

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
project_dir="$(cd -- "$script_dir/.." && pwd)"
backend_dir="$project_dir/backend"

if [[ ! -f "$backend_dir/go.mod" || ! -d "$project_dir/frontend" ]]; then
  printf 'Expected backend/go.mod and frontend/ in %s.\n' "$project_dir" >&2
  exit 1
fi

printf 'Starting LabBorrow on port 8080. Press Ctrl+C to stop.\n'
cd "$backend_dir"
exec go run .
