package helpers

import (
	"context"
	"regexp"

	"grovehub/libs/platform/scope"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
)

type sourceKey struct{}

var sourcePattern = regexp.MustCompile("^[a-z][a-z0-9_-]{0,79}$")

type eventStore interface {
	Enqueue(context.Context, dto.Event) error
}

type sourceStore struct {
	store  eventStore
	source string
}

// BindSource constructs a source-bound adapter at trusted service composition.
// It is not an authentication mechanism for untrusted in-process Go code.
func BindSource(store eventStore, source string) eventStore {
	return &sourceStore{store: store, source: source}
}

func (store *sourceStore) Enqueue(ctx context.Context, event dto.Event) error {
	if ctx == nil || store.store == nil || !sourcePattern.MatchString(store.source) {
		return scope.ErrDenied
	}
	if prior, ok := Source(ctx); ok && prior != store.source {
		return scope.ErrDenied
	}
	return store.store.Enqueue(context.WithValue(ctx, sourceKey{}, store.source), event)
}

func Source(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	value, ok := ctx.Value(sourceKey{}).(string)
	return value, ok && sourcePattern.MatchString(value)
}
