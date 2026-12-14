#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
: "${IMAGE:?supply a unique local image tag}"
revision=$(git rev-parse HEAD)
test -z "$(git status --porcelain --untracked-files=normal)" || { echo "Use a clean release checkout" >&2; exit 1; }
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
npm ci
npm run build
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags timetzdata -trimpath -o "$stage/core" ./cmd/core
cp -R apps/web/calendar-dist "$stage/calendar-dist"
cp apps/web/dist/assets/workspace.js "$stage/"
docker build --label "org.opencontainers.image.revision=$revision" --platform linux/arm64 -t "$IMAGE" -f deploy/pi/Dockerfile "$stage"

id=$(docker image inspect --format '{{.Id}}' "$IMAGE")
test "$(docker image inspect --format '{{.Architecture}} {{.Config.User}}' "$id")" = 'arm64 65534:65534'
candidate=$(docker run --network none --read-only --cap-drop ALL --security-opt no-new-privileges --platform linux/arm64 -d "$id")
trap 'docker rm -f "$candidate" >/dev/null; rm -rf "$stage"' EXIT
sleep 3
test "$(docker inspect --format '{{.State.Running}}' "$candidate")" = true
printf 'IMAGE=%s REVISION=%s EXPECTED_ID=%s\n' "$IMAGE" "$revision" "$id"
