#!/usr/bin/env bash
# Run with a private environment file, never credentials on the command line.
set -euo pipefail
umask 077
export RESTIC_CACHE_DIR=/dev/shm
: "${RESTIC_PASSWORD_FILE:?private recovery key file outside PI_ROOT}"
[[ -s $RESTIC_PASSWORD_FILE && $(stat -c '%a' "$RESTIC_PASSWORD_FILE") =~ ^[46]00$ ]] || exit 2
work=$(mktemp -d /dev/shm/witchup.XXXXXXXX)
trap 'rm -rf -- "$work"' EXIT
export RESTIC_REPOSITORY="$work/repository"
unset RESTIC_PASSWORD RESTIC_PASSWORD_COMMAND
export GOMAXPROCS=2
repo() { restic --no-cache --quiet "$@"; }
case ${1:-} in
  pack)
    : "${PI_ROOT:?}" "${DB_CONTAINER:?}"
    [[ $2 = /* && ! -e $2 && ! -L $2 ]] || exit 2
    [[ $PI_ROOT = /* && $(realpath "$RESTIC_PASSWORD_FILE") != "$(realpath "$PI_ROOT")/"* ]] || exit 2
    mkdir "$work/source"
    cd "$work/source"
    date -u +%s > snapshot-epoch
    docker exec -u postgres "$DB_CONTAINER" pg_dump -Fc -d witchup > database.dump
    for part in attachments config secrets tls admin; do
      test -e "$PI_ROOT/$part"
      unexpected=$(find "$PI_ROOT/$part" ! -type f ! -type d -print -quit)
      [[ -z $unexpected ]] || exit 2
      cp -a -- "$PI_ROOT/$part" .
    done
    find . -type f ! -path ./SHA256SUMS -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS
    repo init
    repo backup .
    repo check --read-data
    (set -C; tar -C "$work" -cf - repository > "$2")
    ;;
  unpack)
    [[ $3 = /* && ! -e $3 && ! -L $3 ]] || exit 2
    # Reject links and special files before extracting an untrusted NAS object.
    python3 - "$2" "$work" <<'PY'
import sys, tarfile
with tarfile.open(sys.argv[1],mode='r:') as src:
    for m in src:
        parts=m.name.split('/')
        if parts[0]!='repository' or '..' in parts or not (m.isfile() or m.isdir()):
            raise ValueError('invalid recovery archive')
        src.extract(m,sys.argv[2],filter='data')
PY
    repo check --read-data
    repo restore latest --target "$3" --verify
    cd "$3"
    sha256sum --quiet -c SHA256SUMS
    ;;
  *) exit 2 ;;
esac
