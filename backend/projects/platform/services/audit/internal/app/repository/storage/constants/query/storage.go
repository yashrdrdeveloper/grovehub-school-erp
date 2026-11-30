package query

const CurrentDatabase = "SELECT current_database()"

const TableStats = `
	SELECT relname, pg_table_size(relid), pg_indexes_size(relid),
	       pg_total_relation_size(relid), n_live_tup, n_dead_tup
	FROM pg_stat_user_tables
	WHERE schemaname = 'audit'
	  AND relname IN ('activities', 'event_receipts', 'rejected_events', 'replay_runs')
	ORDER BY relname`
