set -eu

source_db="groovehub_backup_source_$$"
restore_db="groovehub_backup_restore_$$"
backup_file="/tmp/${restore_db}.dump"

cleanup() {
	PGPASSWORD="$POSTGRES_PASSWORD" dropdb -h 127.0.0.1 -U "$POSTGRES_USER" --if-exists "$restore_db" >/dev/null 2>&1 || true
	PGPASSWORD="$POSTGRES_PASSWORD" dropdb -h 127.0.0.1 -U "$POSTGRES_USER" --if-exists "$source_db" >/dev/null 2>&1 || true
	rm -f "$backup_file"
}
trap cleanup EXIT HUP INT TERM

PGPASSWORD="$POSTGRES_PASSWORD" createdb -h 127.0.0.1 -U "$POSTGRES_USER" "$source_db"
PGPASSWORD="$POSTGRES_PASSWORD" psql -h 127.0.0.1 -U "$POSTGRES_USER" -d "$source_db" -v ON_ERROR_STOP=1 <<'SQL'
CREATE TABLE restore_probe (id integer PRIMARY KEY, value text NOT NULL);
INSERT INTO restore_probe VALUES (1, 'local backup restore passed');
SQL
PGPASSWORD="$POSTGRES_PASSWORD" pg_dump -h 127.0.0.1 -U "$POSTGRES_USER" -Fc -d "$source_db" -f "$backup_file"
PGPASSWORD="$POSTGRES_PASSWORD" createdb -h 127.0.0.1 -U "$POSTGRES_USER" "$restore_db"
PGPASSWORD="$POSTGRES_PASSWORD" pg_restore -h 127.0.0.1 -U "$POSTGRES_USER" -d "$restore_db" "$backup_file"
restored=$(PGPASSWORD="$POSTGRES_PASSWORD" psql -h 127.0.0.1 -U "$POSTGRES_USER" -d "$restore_db" -v ON_ERROR_STOP=1 -Atc 'SELECT value FROM restore_probe WHERE id = 1')
[ "$restored" = 'local backup restore passed' ]
printf 'Local PostgreSQL logical backup and restore passed.\n'
