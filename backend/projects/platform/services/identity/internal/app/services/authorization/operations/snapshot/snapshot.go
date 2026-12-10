package snapshot

import (
	"context"

	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
)

// Loader obtains the current verified tenant actor's authoritative snapshot.
type Loader interface {
	Load(ctx context.Context) (authorizationrepo.Snapshot, error)
}
