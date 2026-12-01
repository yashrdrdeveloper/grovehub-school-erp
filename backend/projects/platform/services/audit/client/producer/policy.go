package producer

// Policy binds an in-process producer to the service that owns its events.
// It is supplied by trusted composition code, not by the request or envelope.
// ValidateActivity owns occurrence-specific business rules.
// SubjectAccount selects the account permitted to see an occurrence in self-search.
// An absent callback assigns no subject. Callers cannot select visibility independently.
// ProjectEvent validates and redacts typed domain events in the owning service.
// A missing ProjectEvent denies typed domain events.
type Policy struct {
	Source           string
	ValidateActivity func(Activity) bool
	SubjectAccount   func(Activity) string
	ProjectEvent     func(Event) (Projection, bool)
}
