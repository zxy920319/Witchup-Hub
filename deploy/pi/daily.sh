#!/usr/bin/env bash
set -euo pipefail
umask 077
cd "$(dirname "$0")"
: "${WEBDAV_DIR:?dedicated HTTPS folder}" "${WEBDAV_CONFIG:?private curl config}" "${PI_ROOT:?}"
[[ $WEBDAV_DIR == https://*/witchup/ && $(stat -c '%a' "$WEBDAV_CONFIG") =~ ^[46]00$ ]] || exit 2
exec 9>/run/witchup-backup.lock
flock -n 9
export DB_CONTAINER
DB_CONTAINER=${DB_CONTAINER:-$(docker compose ps -q db)}
test -n "$DB_CONTAINER"
# Bound temporary memory use. Refuse an undersized staging area before dumping.
available=$(df -Pk /dev/shm | awk 'END {print $4}')
(( available >= 262144 )) || exit 2
stage=$(mktemp -d /dev/shm/witchup-upload.XXXXXXXX)
trap 'rm -rf -- "$stage"' EXIT
name="core-$(date -u +%Y%m%dT%H%M%SZ)-$(cat /proc/sys/kernel/random/uuid).tar"
date -u +%s > "$stage/point"
bash recovery.sh pack "$stage/$name"
dav() {
  curl -q --config "$WEBDAV_CONFIG" --silent --show-error --fail --proto '=https' --max-time 1800 "$@" "$WEBDAV_DIR$name"
}
status=$(dav -H 'If-None-Match: *' -T "$stage/$name" -o /dev/null -w '%{http_code}')
[[ $status =~ ^20[014]$ ]]
expected=$(sha256sum < "$stage/$name")
actual=$(dav | sha256sum)
[[ $actual == "$expected" ]]
install -m 600 "$stage/point" "$PI_ROOT/last-backup.new"
mv "$PI_ROOT/last-backup.new" "$PI_ROOT/last-backup"
echo "Verified $name"
