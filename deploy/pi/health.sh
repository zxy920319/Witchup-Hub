#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
source ./names.sh
: "${PI_ROOT:?}"
free_kib=$(df -Pk "$PI_ROOT" | awk 'END {print $4}')
echo "free_kib=$free_kib"
age=-1
if [[ -f $PI_ROOT/last-backup ]]; then
  read -r epoch < "$PI_ROOT/last-backup"
  [[ $epoch =~ ^[0-9]+$ ]]
  age=$(($(date +%s)-epoch))
fi
echo "verified_backup_age_seconds=$age"
db=${DB_CONTAINER:-$(docker compose ps -q db)}
hub_db=$(wumode_hub_db "$db")
docker exec -i -u postgres "$db" psql -X -v ON_ERROR_STOP=1 -At -d "$hub_db" <<'SQL'
SELECT 'queue|'||state||'|'||count(*) FROM outbox_jobs GROUP BY state;
SELECT 'queue_total|'||count(*)||'|expired_leases|'||count(*) FILTER(WHERE state='leased' AND lease_until<now()) FROM outbox_jobs;
SELECT 'reminders_due|'||count(*) FILTER(WHERE state='pending' AND available_at<=now())||'|unresolved|'||count(*) FILTER(WHERE state IN ('unknown','dead','missed')) FROM outbox_jobs WHERE topic='calendar.reminder';
SELECT 'sync_bindings|'||count(DISTINCT (workspace_id,project_id)) FROM repository_bindings;
SELECT 'provider_last_observation|'||coalesce(max(observed_at)::text,'unknown') FROM evidence_ledger WHERE source_kind='provider_verified';
SELECT 'db_bytes|'||pg_database_size(current_database());
SQL
[[ $age -ge 0 && $age -le 86400 && $free_kib -ge ${MIN_FREE_KIB:-2097152} ]]
