ARG GO_VERSION=1.27
ARG NODE_VERSION=24
ARG BUN_VERSION=1.5.0

FROM node:${NODE_VERSION}-trixie-slim AS node
FROM oven/bun:${BUN_VERSION} AS bun
FROM mcr.microsoft.com/devcontainers/go:2-${GO_VERSION}-trixie AS development

USER root
ARG TZ=America/Belem
ENV TZ=${TZ}

# Avoid the legacy Yarn repository bundled with some Go images.
RUN rm -f /etc/apt/sources.list.d/yarn.list \
    && apt-get update \
    && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
        fish poppler-utils tesseract-ocr tesseract-ocr-por tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && ln -snf "/usr/share/zoneinfo/$TZ" /etc/localtime \
    && echo "$TZ" > /etc/timezone

# Bun runs the frontend. Keep a single Node installation for Claude tooling.
COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /usr/local/lib/node_modules /usr/local/lib/node_modules
COPY --from=bun /usr/local/bin/bun /usr/local/bin/bun
RUN rm -rf /usr/local/share/nvm \
    && ln -sf /usr/local/lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
    && ln -sf /usr/local/lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx \
    && ln -sf /usr/local/lib/node_modules/corepack/dist/corepack.js /usr/local/bin/corepack \
    && ln -sf /usr/local/bin/bun /usr/local/bin/bunx \
    && node --version && npm --version && bun --version

# Docker initializes new named volumes from these mount points.
RUN install -d -o vscode -g vscode \
    /go/bin /go/pkg /workspaces/frontend/node_modules \
    /home/vscode/.claude /home/vscode/.ruflo-project \
    /home/vscode/.local /home/vscode/.local/share \
    /home/vscode/.bun /home/vscode/.bun/install /home/vscode/.bun/install/cache

USER vscode
WORKDIR /workspaces
CMD ["fish"]
