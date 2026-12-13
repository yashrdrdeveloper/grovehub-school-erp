package impl_test

import (
	"context"
	"errors"
	"testing"

	foundationclient "grovehub/services/foundation/client/person"
	foundationaccessor "grovehub/services/identity/internal/app/accessor/foundation"
	foundationimpl "grovehub/services/identity/internal/app/accessor/foundation/impl"
)

type personClientStub struct {
	foundationclient.Client
	get     func(context.Context, foundationclient.GetPersonByGIDRequest) (foundationclient.Person, error)
	resolve func(context.Context, foundationclient.ResolvePersonRequest) (foundationclient.Person, error)
}

func (stub personClientStub) GetPersonByGID(ctx context.Context, request foundationclient.GetPersonByGIDRequest) (foundationclient.Person, error) {
	return stub.get(ctx, request)
}

func (stub personClientStub) ResolvePerson(ctx context.Context, request foundationclient.ResolvePersonRequest) (foundationclient.Person, error) {
	return stub.resolve(ctx, request)
}

func TestAccessorForwardsFoundationRequestsAndContext(t *testing.T) {
	type contextKey struct{}
	marker := new(int)
	wantErr := errors.New("upstream failure")
	client := personClientStub{
		get: func(ctx context.Context, request foundationclient.GetPersonByGIDRequest) (foundationclient.Person, error) {
			if ctx.Value(contextKey{}) != marker {
				t.Fatal("GetPersonByGID did not preserve the caller context")
			}
			if request.Params.GID != "person-gid" {
				t.Fatalf("unexpected request: %#v", request)
			}
			return foundationclient.Person{GID: "person-gid"}, wantErr
		},
		resolve: func(ctx context.Context, request foundationclient.ResolvePersonRequest) (foundationclient.Person, error) {
			if ctx.Value(contextKey{}) != marker {
				t.Fatal("ResolvePerson did not preserve the caller context")
			}
			if request.RequestBody.Email != "person@example.test" {
				t.Fatalf("unexpected request: %#v", request)
			}
			return foundationclient.Person{GID: "resolved-gid"}, nil
		},
	}
	var accessor foundationaccessor.Accessor = foundationimpl.New(client)
	ctx := context.WithValue(context.Background(), contextKey{}, marker)

	person, err := accessor.GetPersonByGID(ctx, foundationaccessor.GetPersonByGIDRequest{Params: foundationaccessor.PersonByGID{GID: "person-gid"}})
	if person.GID != "person-gid" || !errors.Is(err, wantErr) {
		t.Fatalf("GetPersonByGID result = (%#v, %v), want original result and error", person, err)
	}
	person, err = accessor.ResolvePerson(ctx, foundationaccessor.ResolvePersonRequest{RequestBody: foundationaccessor.ResolvePerson{Email: "person@example.test"}})
	if err != nil || person.GID != "resolved-gid" {
		t.Fatalf("ResolvePerson result = (%#v, %v), want resolved person", person, err)
	}
}
