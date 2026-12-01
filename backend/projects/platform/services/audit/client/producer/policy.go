package producer

// Policy binds an in-process producer to the service that owns its events.
// It is supplied by trusted composition code, not by the request or envelope.
// ValidateActivity owns occurrence-specific business rules.
// ProjectEvent validates and redacts typed domain events in the owning service.
// A missing ProjectEvent denies typed domain events.
type Policy struct {
	Source           string
	ValidateActivity func(Activity) bool
	ProjectEvent     func(Event) (Projection, bool)
}
