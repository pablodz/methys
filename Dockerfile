# ── Build stage ──────────────────────────────────────────
FROM golang:1.26 AS builder

WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /kubeconfig-server main.go

# ── Runtime stage ────────────────────────────────────────
FROM ubuntu:24.04

# System deps
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates curl gnupg unzip less jq git openssh-client xdg-utils \
    && rm -rf /var/lib/apt/lists/*

# kubectl
RUN curl -fsSL https://pkgs.k8s.io/core:/stable:/v1.32/deb/Release.key | gpg --dearmor -o /usr/share/keyrings/k8s.gpg \
    && echo "deb [signed-by=/usr/share/keyrings/k8s.gpg] https://pkgs.k8s.io/core:/stable:/v1.32/deb/ /" | tee /etc/apt/sources.list.d/k8s.list \
    && apt-get update && apt-get install -y --no-install-recommends kubectl \
    && rm -rf /var/lib/apt/lists/*

# glab (GitLab CLI)
RUN curl -fsSL https://gitlab.com/gitlab-org/cli/-/releases/v1.51.0/downloads/glab_1.51.0_linux_amd64.deb -o /tmp/glab.deb \
    && apt-get update && apt-get install -y --no-install-recommends /tmp/glab.deb \
    && rm -rf /var/lib/apt/lists/* /tmp/glab.deb

# AWS CLI v2
RUN curl -fsSL https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip -o /tmp/awscliv2.zip \
    && unzip /tmp/awscliv2.zip -d /tmp \
    && /tmp/aws/install \
    && rm -rf /tmp/awscliv2.zip /tmp/aws

# OpenCode (CLI + Web server)
RUN curl -fsSL https://opencode.ai/install | bash \
    && ln -sf /root/.opencode/bin/opencode /usr/local/bin/opencode

# Kubeconfig UI (Go binary from builder)
COPY --from=builder /kubeconfig-server /usr/local/bin/kubeconfig-server

# Git config (pull sin conflictos)
RUN git config --global user.name "Incident Responder" \
    && git config --global user.email "responder@local" \
    && git config --global pull.ff only \
    && git config --global core.autocrlf input

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

WORKDIR /workspace
ENTRYPOINT ["/entrypoint.sh"]
