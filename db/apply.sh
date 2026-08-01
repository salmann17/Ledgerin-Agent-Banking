#!/usr/bin/env bash
# Menjalankan seluruh DDL (db/script) lalu seeder (db/seed) ke container ledgerin-db.
# Pemakaian:
#   bash db/apply.sh            -> struktur saja
#   bash db/apply.sh --seed     -> struktur + seeder
#   bash db/apply.sh --reset --seed -> drop schema public, buat ulang, isi seeder
set -euo pipefail

CONTAINER="${LEDGERIN_DB_CONTAINER:-ledgerin-db}"
DB="${LEDGERIN_DB_NAME:-ledgerin}"
USER_DB="${LEDGERIN_DB_USER:-postgres}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

WITH_SEED=0
RESET=0
for arg in "$@"; do
  case "$arg" in
    --seed) WITH_SEED=1 ;;
    --reset) RESET=1 ;;
  esac
done

psql_run() { docker exec -i "$CONTAINER" psql -v ON_ERROR_STOP=1 -U "$USER_DB" -d "$DB" "$@"; }

if [ "$RESET" = "1" ]; then
  echo ">> reset schema public"
  psql_run -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;" >/dev/null
fi

run_dir() {
  local dir="$1"
  ls "$ROOT/$dir"/*.sql 2>/dev/null | sort -t/ -k3 -V | while read -r file; do
    echo ">> $dir/$(basename "$file")"
    psql_run -q < "$file"
  done
}

run_dir db/script
[ "$WITH_SEED" = "1" ] && run_dir db/seed

echo ">> selesai"
