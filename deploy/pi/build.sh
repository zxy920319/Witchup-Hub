#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
: "${IMAGE:?supply a unique local image tag}"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
npm ci
npm run build
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags timetzdata -trimpath -o "$stage/core" ./cmd/core
cp -R apps/web/calendar-dist "$stage/calendar-dist"
cp apps/web/dist/assets/workspace.js "$stage/"
docker build --platform linux/arm64 -t "$IMAGE" -f deploy/pi/Dockerfile "$stage"
