#!/usr/bin/env bash

# cronjob
# systemd-cat -t backup db-backup.sh

date="$(date +'%Y-%m-%d')"
pg_dump cloud_castle | gzip > "/backup/cloud_castle_${date}.sql.gz"
