package dispatch

import "time"

const (
	dispatchBatchSize            = 4
	dispatchLease                = 90 * time.Second
	brokerPublishTimeout         = 10 * time.Second
	defaultDispatchInterval      = time.Second
	pruneCheckInterval           = time.Minute
	sentEventRetention           = 24 * time.Hour
	pruneBatchSize               = 500
	deliveryFailureMessage       = "messaging outbox delivery failed"
	deliveryBatchFailureMessage  = "messaging delivery batch failed"
	retentionPruneFailureMessage = "messaging retention prune failed"
	eventIDLogKey                = "eventId"
	attemptLogKey                = "attempt"
	errorLogKey                  = "error"
)
