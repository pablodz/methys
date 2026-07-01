#!/bin/bash
set -euo pipefail

# ── glab auth ──────────────────────────────────────────
if [ -n "${GITLAB_TOKEN:-}" ]; then
    glab auth login --host gitlab.com --token "$GITLAB_TOKEN" --stdin 2>/dev/null || true
    echo "[entrypoint] glab authenticated"
fi

# ── git auth via GITLAB_TOKEN ──────────────────────────
if [ -n "${GITLAB_TOKEN:-}" ]; then
    git config --global url."https://gitlab-ci-token:${GITLAB_TOKEN}@gitlab.com/".insteadOf "https://gitlab.com/"
    echo "[entrypoint] git configured with token"
fi

# ── kubeconfig desde env var (sobrescribe siempre) ────
if [ -n "${KUBECONFIG_CONTENT:-}" ]; then
    mkdir -p "$HOME/.kube"
    echo "$KUBECONFIG_CONTENT" > "$HOME/.kube/config"
    chmod 600 "$HOME/.kube/config"
    echo "[entrypoint] kubeconfig written from KUBECONFIG_CONTENT"
fi

echo "[entrypoint] Starting kubeconfig UI on port ${KUBECONFIG_UI_PORT:-4097}..."
kubeconfig-server &

echo "[entrypoint] Starting OpenCode Web..."
exec env OPENCODE_SERVER_PASSWORD="${OPENCODE_SERVER_PASSWORD:-}" opencode web --hostname 0.0.0.0 --port 4096
