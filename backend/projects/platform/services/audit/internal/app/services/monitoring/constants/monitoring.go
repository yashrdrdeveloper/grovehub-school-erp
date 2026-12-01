package constants

import "time"

const (
	ProbeInterval = 10 * time.Second
	ProbeTimeout  = 2 * time.Second
	ProbeMaxAge   = 30 * time.Second
)

const (
	MeterName            = "grovehub/audit/consumer"
	DeliveriesMetric     = "grovehub.audit.consumer.deliveries"
	DurationMetric       = "grovehub.audit.consumer.duration"
	InterruptionsMetric  = "grovehub.audit.consumer.interruptions"
	SubscribedMetric     = "grovehub.audit.consumer.subscribed"
	ReadyMetric          = "grovehub.audit.ready"
	DestinationAttribute = "messaging.destination.name"
	OutcomeAttribute     = "grovehub.audit.outcome"
	EventUnit            = "{event}"
	DurationUnit         = "s"
	InterruptionUnit     = "{interruption}"
	GaugeUnit            = "1"
)
