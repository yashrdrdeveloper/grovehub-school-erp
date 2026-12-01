package helpers

import "database/sql"

// Scanner is shared by single-row and multi-row SQL projections.
type Scanner interface {
	Scan(dest ...any) error
}

// CollectRows owns the rows lifecycle and preserves the repository's scan and
// iteration error semantics. Query construction and authorization remain local.
func CollectRows[T any](rows *sql.Rows, capacity int, scan func(Scanner) (T, error)) ([]T, error) {
	defer rows.Close()

	values := make([]T, 0, capacity)
	for rows.Next() {
		value, err := scan(rows)
		if err != nil {
			return nil, err
		}

		values = append(values, value)
	}

	return values, rows.Err()
}
