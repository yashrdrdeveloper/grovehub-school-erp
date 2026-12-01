package producer

// Policy binds an in-process producer to the service that owns its events.
// It is supplied by trusted composition code, not by the request or envelope.
// ValidateActivity owns occurrence-specific business rules.
// ValidateEvent owns the service's typed domain event publication rules.
// A missing ValidateEvent denies typed domain events.
type Policy struct {
	Source           string
	ValidateActivity func(Activity) bool
	ValidateEvent    func(Event) bool
}
