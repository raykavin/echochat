FROM oven/bun:1.5.0 AS bun
FROM mcr.microsoft.com/devcontainers/go:2-1.27-trixie

COPY --from=bun /usr/local/bin/bun /usr/local/bin/bun
RUN ln -sf /usr/local/bin/bun /usr/local/bin/bunx && bun --version
