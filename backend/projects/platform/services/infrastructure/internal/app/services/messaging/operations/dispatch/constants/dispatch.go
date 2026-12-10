package constants

import "time"

const (
	DispatchBatchSize            = 4
	DispatchLease                = 90 * time.Second
	BrokerPublishTimeout         = 10 * time.Second
	DefaultDispatchInterval      = time.Second
	PruneCheckInterval           = time.Minute
	SentEventRetention           = 24 * time.Hour
	PruneBatchSize               = 500
	DeliveryFailureMessage       = "messaging outbox delivery failed"
	DeliveryBatchFailureMessage  = "messaging delivery batch failed"
	RetentionPruneFailureMessage = "messaging retention prune failed"
	EventIDLogKey                = "eventId"
	AttemptLogKey                = "attempt"
	ErrorLogKey                  = "error"
	MinimumRetryDelay            = 1
	MaximumRetryDelay            = 64
	RetryBackoffMultiplier       = 2
	RetryDelayUnit               = time.Second
)
