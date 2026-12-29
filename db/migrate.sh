#!/bin/sh
# Rejoue les migrations à partir de la 003, toutes écrites pour ne rien faire
# quand elles sont déjà appliquées. Les 001 et 002 créent la base : PostgreSQL
# les joue une seule fois, à la création du volume.
set -eu
for file in /db/migrations/*.sql; do
  case "$file" in */001_*|*/002_*) continue ;; esac
  echo "→ $(basename "$file")"
  psql -v ON_ERROR_STOP=1 -q -f "$file"
done
