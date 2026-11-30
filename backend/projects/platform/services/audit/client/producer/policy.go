package producer

// Policy binds an in-process producer to the service that owns its events.
// It is supplied by trusted composition code, not by the request or envelope.
// ValidateActivity is the owning service's business policy.
type Policy struct {
	Source           string
	ValidateActivity func(Activity) bool
}
