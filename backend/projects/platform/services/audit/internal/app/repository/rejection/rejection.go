package rejection

import "context"

type Repository interface {
	Record(ctx context.Context, eventType string, payload []byte, reason string) error
}

// Storage adds startup checks without expanding the business repository contract.
type Storage interface {
	Repository
	Check() error
}
