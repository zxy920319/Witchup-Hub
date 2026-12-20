#!/bin/sh
# Exercise real Docker cleanup without building the Hub or contacting the Pi.
set -eu
cd "$(dirname "$0")/../.."
BUILD_PID=$$
if [ -r /proc/$$/winpid ]; then BUILD_PID=$(cat /proc/$$/winpid); fi
REVISION=$(git rev-parse HEAD)
RUN_ID=tmp.$(node -p "require('crypto').randomBytes(8).toString('hex')")
IMAGE=witchup:probe-$RUN_ID
export BUILD_PID REVISION RUN_ID IMAGE
lease() { node deploy/pi/build-lifecycle.mjs "$1"; }
lease begin
if [ "${1:-}" = interrupted ]; then
  printf 'FROM scratch\nCMD ["/probe"]\n' | docker build --quiet -t "$IMAGE" \
    --label witchup.product=hub --label witchup.temporary=true --label witchup.purpose=release \
    --label "witchup.run=$RUN_ID" --label "org.opencontainers.image.revision=$REVISION" - >/dev/null
  docker create --label witchup.product=hub --label witchup.temporary=true \
    --label witchup.purpose=smoke --label "witchup.run=$RUN_ID" "$IMAGE" >/dev/null
  echo "$IMAGE"
  # Simulate a process killed before it can invoke its exit trap.
  exit 0
fi
trap 'lease finish' EXIT
if [ "${1:-}" = next ]; then exit 0; fi
if RUN_ID=tmp.other lease begin 2>/dev/null; then echo "Tag claimed twice"; exit 1; fi
old=$(sh deploy/pi/test-build-cleanup.sh interrupted)
docker image inspect "$old" >/dev/null
sh deploy/pi/test-build-cleanup.sh next
test -z "$(docker image ls -q "$old")"
test -z "$(docker ps -aq --filter "label=witchup.run=${old#witchup:probe-}")"
echo "PASS interrupted image and smoke cleanup, active tag protected"
