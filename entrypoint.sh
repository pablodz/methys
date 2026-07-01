#!/bin/bash
set -euo pipefail

# ── kubeconfig desde env var (sobrescribe siempre) ────
if [ -n "${KUBECONFIG_CONTENT:-}" ]; then
    mkdir -p "$HOME/.kube"
    echo "$KUBECONFIG_CONTENT" > "$HOME/.kube/config"
    chmod 600 "$HOME/.kube/config"
    echo "[entrypoint] kubeconfig written from KUBECONFIG_CONTENT"
fi

echo "[entrypoint] Starting kubeconfig UI on port ${KUBECONFIG_UI_PORT:-4097}..."
if [ -n "${SYNC_REPOS:-}" ]; then
    echo "[entrypoint] SYNC_REPOS configured with $(echo "$SYNC_REPOS" | wc -w) repos"
fi
kubeconfig-server &

echo "[entrypoint] Starting OpenCode Web..."
exec env OPENCODE_SERVER_PASSWORD="${OPENCODE_SERVER_PASSWORD:-}" opencode web --hostname 0.0.0.0 --port 4096
