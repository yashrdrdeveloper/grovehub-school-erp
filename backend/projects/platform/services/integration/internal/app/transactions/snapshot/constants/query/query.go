package query

const (
	ReadOnlyRepeatableRead = "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ, READ ONLY"
	CurrentDatabaseTime    = "SELECT CURRENT_TIMESTAMP"
)
