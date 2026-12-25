# Operator migrate from Witchup install names

This repository change does **not** deploy and does **not** rename production data. Existing installs keep working by reading the old database name and old paths when the new ones are absent. Run the steps below only with explicit operator authorization, a verified backup, and writers stopped.

New installs write:

- Compose project `wumode-pi`
- PostgreSQL database `wumode`
- release tree `/opt/wumode`
- backup environment `/etc/wumode/backup.env`
- systemd units `wumode-backup.service` and `wumode-backup.timer`
- NAS directory `wumode/`
- staging mount `/mnt/wumode-stage`
- local image tags `wumode:` and build records in `~/.wumode/hub-builds`

Until those new names exist, scripts and Core still read:

- Compose project `witchup-pi`
- database `witchup`
- `/opt/witchup`, `/etc/witchup`
- NAS directory `witchup/`
- `/mnt/witchup-stage`
- image tags `witchup:` and `~/.witchup/hub-builds`
- volume marker `.witchup-volume`

## Existing host

1. Take a verified backup with the currently installed scripts. Keep the last known-good archive.
2. Stop Core writers and the existing `witchup-backup.timer`.
3. Pin the running stack until cutover: `export COMPOSE_PROJECT_NAME=witchup-pi`.
4. Rename the database only after every session has disconnected:

```sh
docker compose exec -T db psql -U postgres -d postgres -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname='witchup' AND pid<>pg_backend_pid();"
docker compose exec -T db psql -U postgres -d postgres -c "ALTER DATABASE witchup RENAME TO wumode;"
```

5. Move the release and environment directories, or bind-mount them:

```sh
mv /opt/witchup /opt/wumode
mv /etc/witchup /etc/wumode
```

6. Point `WEBDAV_DIR` at the NAS folder `wumode/`. Copy or rename the existing `witchup/` objects. Keep old archives readable until restore tests pass.
7. Remount the backup volume at `/mnt/wumode-stage`, or leave `/mnt/witchup-stage` in place; the scripts use the old mount when the new one is absent.
8. Install `wumode-backup.service` and `wumode-backup.timer`. Disable the Witchup units. Reload systemd.
9. Start the stack as `wumode-pi` with `POSTGRES_DB` unused on an already initialized volume. Confirm Core health against `dbname=wumode`.
10. Run `bash health.sh` and a restore drill before enabling the new timer.

Do not create an empty `wumode` database beside a populated `witchup` database. Core prefers `wumode` when both exist.

## Identities left unchanged

Project UUIDs, device bindings, signatures, GitHub numeric repository IDs, calendar ICS UIDs ending in `@witchup`, the calendar feed hash prefix `witchup/calendar/v1:`, and the owner cookie `__Host-witchup-owner` stay as they are. Changing the ICS UID suffix would mint new event identities in subscribed calendars.
