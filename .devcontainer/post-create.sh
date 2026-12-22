#!/bin/sh
set -eu

# Dev Containers can remap the vscode UID after Docker creates the volumes.
for dir in /go/bin /go/pkg /workspaces/frontend/node_modules \
    "$HOME/.bun/install/cache" "$HOME/.claude" "$HOME/.ruflo-project"
do
    if [ ! -w "$dir" ]; then
        sudo chown vscode:vscode "$dir"
    fi
done

exec make setup
