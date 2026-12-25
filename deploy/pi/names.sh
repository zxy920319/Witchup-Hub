# Resolve live install names. New writes use WuMode; existing Witchup installs
# keep working when the new database or path is absent.
# Sourced by Pi operator scripts. Never prints secrets.

wumode_compose_project() {
  if [[ -n ${COMPOSE_PROJECT_NAME:-} ]]; then
    printf '%s\n' "$COMPOSE_PROJECT_NAME"
    return
  fi
  if command -v docker >/dev/null 2>&1; then
    if docker compose -p wumode-pi ps -q 2>/dev/null | grep -q .; then
      printf '%s\n' wumode-pi
      return
    fi
    if docker compose -p witchup-pi ps -q 2>/dev/null | grep -q .; then
      printf '%s\n' witchup-pi
      return
    fi
  fi
  printf '%s\n' wumode-pi
}

wumode_hub_db() {
  local container=${1:?}
  local name
  name=$(docker exec -u postgres "$container" psql -XAt -d postgres -c "SELECT datname FROM pg_database WHERE datname IN ('wumode','witchup') ORDER BY CASE datname WHEN 'wumode' THEN 0 ELSE 1 END LIMIT 1" 2>/dev/null || true)
  case "$name" in
    wumode|witchup) printf '%s\n' "$name" ;;
    *) printf '%s\n' wumode ;;
  esac
}

wumode_stage_volume() {
  if [[ -n ${WUMODE_STAGE:-} ]]; then
    printf '%s\n' "$WUMODE_STAGE"
    return
  fi
  if [[ -d /mnt/wumode-stage ]]; then
    printf '%s\n' /mnt/wumode-stage
    return
  fi
  if [[ -d /mnt/witchup-stage ]]; then
    printf '%s\n' /mnt/witchup-stage
    return
  fi
  printf '%s\n' /mnt/wumode-stage
}

wumode_install_root() {
  if [[ -d /opt/wumode ]]; then
    printf '%s\n' /opt/wumode
  elif [[ -d /opt/witchup ]]; then
    printf '%s\n' /opt/witchup
  else
    printf '%s\n' /opt/wumode
  fi
}

wumode_etc_dir() {
  if [[ -d /etc/wumode ]]; then
    printf '%s\n' /etc/wumode
  elif [[ -d /etc/witchup ]]; then
    printf '%s\n' /etc/witchup
  else
    printf '%s\n' /etc/wumode
  fi
}

if [[ -z ${COMPOSE_PROJECT_NAME:-} ]]; then
  COMPOSE_PROJECT_NAME=$(wumode_compose_project)
  export COMPOSE_PROJECT_NAME
fi
