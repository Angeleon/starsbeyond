#!/usr/bin/env bash
# Launcher for the starsbeyond-planner MCP server.
# Builds the binary when missing or older than the Go sources, resolves Mongo
# config (client env > repo .env > local default), then execs the server.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
NAME="mcp-planner"
BIN="$ROOT/bin/$NAME"

if [ ! -x "$BIN" ] || [ -n "$(find "$ROOT/cmd/$NAME" "$ROOT/internal" -name '*.go' -newer "$BIN" -print -quit 2>/dev/null)" ]; then
  (cd "$ROOT" && go build -o "bin/$NAME" "./cmd/$NAME") >&2
fi

_uri="${MONGODB_URI:-}"
_db="${MONGODB_DATABASE:-}"
if [ -f "$ROOT/.env" ]; then
  set -a
  # shellcheck disable=SC1091
  . "$ROOT/.env"
  set +a
fi
[ -n "$_uri" ] && MONGODB_URI="$_uri"
[ -n "$_db" ] && MONGODB_DATABASE="$_db"
export MONGODB_URI="${MONGODB_URI:-mongodb://127.0.0.1:27017}"
export MONGODB_DATABASE="${MONGODB_DATABASE:-starsbeyond}"

exec "$BIN"
