#!/usr/bin/env sh
set -eu

IMAGE="${IMAGE:-serveralive/serveralive}"
TAG="${TAG:-latest}"
PUSH="${PUSH:-false}"

if ! docker buildx inspect sa-multiarch >/dev/null 2>&1; then
  docker buildx create --name sa-multiarch --driver docker-container --use
else
  docker buildx use sa-multiarch
fi

if [ "$PUSH" = "true" ]; then
  echo "==> Building and pushing ${IMAGE}:${TAG} for linux/amd64,linux/arm64..."
  docker buildx build --platform linux/amd64,linux/arm64 -t "${IMAGE}:${TAG}" --push .
else
  mkdir -p dist
  echo "==> Exporting linux/amd64 & linux/arm64 Docker image archives into ./dist..."
  docker buildx build --platform linux/amd64 -t "${IMAGE}:${TAG}-amd64" --output type=docker,dest=dist/serveralive-linux-amd64.tar .
  docker buildx build --platform linux/arm64 -t "${IMAGE}:${TAG}-arm64" --output type=docker,dest=dist/serveralive-linux-arm64.tar .
  echo "==> Done: dist/serveralive-linux-amd64.tar & dist/serveralive-linux-arm64.tar"
fi
