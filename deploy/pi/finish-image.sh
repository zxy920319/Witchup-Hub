#!/bin/sh
# Local release tags only. Never prune the daemon or remove an image by ID.
set -eu
: "${IMAGE:?}" "${EXPECTED_ID:?}" "${RUN_ID:?}" "${REVISION:?}"
test -z "${DOCKER_HOST:-}" || exit 2
case "$(docker context inspect --format '{{.Endpoints.docker.Host}}')" in
  npipe:*|unix:*) ;;
  *) exit 2 ;;
esac
case "$IMAGE" in witchup:*) ;; *) exit 2 ;; esac
test "$(docker image inspect --format '{{.Id}} {{index .Config.Labels "org.opencontainers.image.revision"}} {{index .Config.Labels "witchup.product"}} {{index .Config.Labels "witchup.purpose"}} {{index .Config.Labels "witchup.temporary"}} {{index .Config.Labels "witchup.run"}}' "$IMAGE")" = "$EXPECTED_ID $REVISION hub release true $RUN_ID"
users=$(docker ps -aq --filter "ancestor=$EXPECTED_ID")
test -z "$users" || { echo "Image still referenced" >&2; exit 1; }
docker image rm --no-prune "$IMAGE"
