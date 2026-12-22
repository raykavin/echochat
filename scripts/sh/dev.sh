#!/usr/bin/env bash
set -eu
ECHOCHAT_DEMO=true ./bin/echochat &
api=$!
(cd frontend && exec node node_modules/vite/bin/vite.js) &
web=$!
trap 'kill "$api" "$web" 2>/dev/null || true; wait || true' EXIT
trap 'exit 130' INT TERM
wait -n "$api" "$web"
