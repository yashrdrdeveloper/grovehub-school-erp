package constants

import "time"

const (
	Pattern = "POST /audit/restricted/operator-activities"
	SearchPattern = "POST /audit/restricted/operator-activities/search"
	Scope = "internal.audit.operator.write"
	ReadScope = "internal.audit.operator.read"
	WriterSubject = "internal-tool-audit"
	ReaderSubject = "internal-tool-audit-reader"
	MaxBodyBytes = 4096
	RequestTimeout = 5 * time.Second
)
