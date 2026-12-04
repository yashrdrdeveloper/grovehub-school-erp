package authentication

import "time"

const (
	ReconciliationBatchSize        = 20
	ReconciliationMaxBatchSize     = 100
	ReconciliationInterval         = 15 * time.Second
	ReconciliationOperationTimeout = 5 * time.Second
	ReconciliationWarning          = "Identity tenant session reconciliation incomplete; retry on next sweep"
)
