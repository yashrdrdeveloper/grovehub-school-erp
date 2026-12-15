package rejection

import "context"

// @Repository entity=RejectedEvent
type Repository interface {
	Record(ctx context.Context, eventType string, payload []byte, reason string) error
}

// Storage adds startup checks without expanding the business repository contract.
type Storage interface {
	Repository
	Check(ctx context.Context) error
}
