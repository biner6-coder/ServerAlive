# syntax=docker/dockerfile:1

# ==============================================================================
# Stage 1: Build Vue 3 + TypeScript Frontend (Runs natively on BUILDPLATFORM)
# ==============================================================================
FROM --platform=$BUILDPLATFORM node:lts-alpine AS web-builder
WORKDIR /src/web

COPY web/package.json web/package-lock.json* ./
RUN npm install

COPY web/ ./
# Vite outputs directly to ../internal/webui/dist
RUN npm run build

# ==============================================================================
# Stage 2: Cross-Compile Pure-Go Server Binary (Zero CGO: linux/amd64 & arm64)
# ==============================================================================
FROM --platform=$BUILDPLATFORM golang:alpine AS server-builder
WORKDIR /src

ARG TARGETOS=linux
ARG TARGETARCH=amd64

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=web-builder /src/internal/webui/dist ./internal/webui/dist

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/serveralive ./cmd/server

# ==============================================================================
# Stage 3: Minimal Production Runtime Image (linux/amd64 & linux/arm64)
# ==============================================================================
FROM alpine:3.21
WORKDIR /app

LABEL org.opencontainers.image.title="ServerAlive (测试版 v0.1.0-beta)" \
      org.opencontainers.image.description="ServerAlive Beta - UniFi 风格网络拓扑白板与自建服务监控导航面板" \
      org.opencontainers.image.version="v0.1.0-beta" \
      org.opencontainers.image.source="https://github.com/biner6-coder/ServerAlive"

RUN apk add --no-cache ca-certificates tzdata && \
    mkdir -p /app/data

COPY --from=server-builder /out/serveralive /app/serveralive

# Default customizable ports and data directory
ENV TZ=Asia/Shanghai \
    SA_UI_PORT=10100 \
    SA_AGENT_PORT=10101 \
    SA_DATA_DIR=/app/data

EXPOSE 10100 10101
VOLUME ["/app/data"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/app/serveralive", "-healthcheck"]

ENTRYPOINT ["/app/serveralive"]
