# Sourced by daily.sh and recovery.sh. The dedicated block device is the hard limit.
volume=/mnt/witchup-stage
[[ $(realpath -e "$volume") == "$volume" && $(stat -c '%u:%a' "$volume") == 0:700 ]] || exit 2
source_device=$(findmnt -rn -M "$volume" -t ext4 -o SOURCE)
[[ $(lsblk -dnro TYPE "$source_device") == crypt ]] || {
  echo "Expected a dedicated encrypted backup volume" >&2
  exit 2
}

# One private scratch directory per lock. Recover only this job's residue.
scratch() {
  local dir="$volume/$1"
  if [[ -e $dir ]]; then
    [[ -d $dir && ! -L $dir && $(stat -c '%u:%a' "$dir") == 0:700 ]] || exit 2
    [[ -f $dir/.witchup-scratch && ! -L $dir/.witchup-scratch ]] || {
      echo "Refusing to remove unmarked directory" >&2
      exit 2
    }
    rm -rf --one-file-system -- "$dir"
  fi
  mkdir -m 700 -- "$dir"
  touch "$dir/.witchup-scratch"
}

size_kib() {
  du -sk --apparent-size -- "$@" | awk '{sum+=$1} END {printf "%.0f\n",sum}'
}

space() {
  local path=$1 need=$2 free
  free=$(df -Pk -- "$path" | awk 'END {print $4}')
  [[ $free =~ ^[0-9]+$ && $need -gt 0 ]] || exit 2
  printf 'Backup %s required_KiB=%s free_KiB=%s\n' "$3" "$need" "$free" >&2
  (( free >= need )) || { echo "Insufficient backup space" >&2; exit 2; }
}
