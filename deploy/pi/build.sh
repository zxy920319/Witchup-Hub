#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
: "${IMAGE:?supply a unique local image tag}"
revision=$(git rev-parse HEAD)
test -z "$(git status --porcelain --untracked-files=normal)" || { echo "Use a clean release checkout" >&2; exit 1; }
case "$IMAGE" in witchup:*) ;; *) echo "Use a witchup: tag" >&2; exit 2 ;; esac
test -z "${DOCKER_HOST:-}" || exit 2
case "$(docker context inspect --format '{{.Endpoints.docker.Host}}')" in npipe:*|unix:*) ;; *) exit 2 ;; esac
docker info >/dev/null
docker image ls --filter label=witchup.product=hub --filter label=witchup.temporary=true --format 'Check prior run {{.Repository}}:{{.Tag}} {{.ID}}'
if docker image inspect "$IMAGE" >/dev/null 2>&1; then echo "Tag in use" >&2; exit 1; fi
stage=$(mktemp -d)
RUN_ID=${stage##*/}
export RUN_ID IMAGE
cleanup() {
  result=$?
  trap - EXIT
  if [ -n "${candidate:-}" ]; then
    docker rm -fv "$candidate" >/dev/null || result=1
  fi
  if [ "$result" != 0 ] && docker image inspect "$IMAGE" >/dev/null 2>&1; then
    EXPECTED_ID=$(docker image inspect --format '{{.Id}}' "$IMAGE") REVISION=$revision sh deploy/pi/finish-image.sh || echo "Check $IMAGE before retry" >&2
  fi
  rm -rf "$stage"
  exit "$result"
}
trap cleanup EXIT
trap 'exit 130' INT TERM HUP
npm ci
npm run build
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags timetzdata -trimpath -o "$stage/core" ./cmd/core
cp -R apps/web/calendar-dist "$stage/calendar-dist"
builder=witchup-hub-builds
if ! docker buildx inspect "$builder" >/dev/null 2>&1; then
  docker buildx create --name "$builder" --driver docker-container --buildkitd-config deploy/pi/buildkitd.toml >/dev/null
fi
docker buildx build --builder "$builder" --load --label witchup.product=hub --label witchup.purpose=release --label witchup.temporary=true --label "witchup.run=$RUN_ID" --label "org.opencontainers.image.revision=$revision" --platform linux/arm64 -t "$IMAGE" -f deploy/pi/Dockerfile "$stage"

id=$(docker image inspect --format '{{.Id}}' "$IMAGE")
test "$(docker image inspect --format '{{.Architecture}} {{.Config.User}}' "$id")" = 'arm64 65534:65534'
candidate=$(docker run --label witchup.purpose=smoke --label "witchup.run=$RUN_ID" --network none --read-only --cap-drop ALL --security-opt no-new-privileges --platform linux/arm64 -d "$id")
sleep 3
test "$(docker inspect --format '{{.State.Running}}' "$candidate")" = true
printf 'IMAGE=%s REVISION=%s EXPECTED_ID=%s RUN_ID=%s\n' "$IMAGE" "$revision" "$id" "$RUN_ID"
