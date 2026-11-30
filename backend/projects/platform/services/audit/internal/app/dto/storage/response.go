package storage

// StorageTable contains database-wide operational estimates, not tenant data.
// PostgreSQL statistics may be stale or reset; they are not exact row counts.
type StorageTable struct {
	Name          string `json:"name"`
	TableBytes    int64  `json:"tableBytes"`
	IndexBytes    int64  `json:"indexBytes"`
	TotalBytes    int64  `json:"totalBytes"`
	EstimatedRows int64  `json:"estimatedRows"`
	DeadRows      int64  `json:"estimatedDeadRows"`
}
