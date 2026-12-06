package impl_test

import (
	"context"
	"errors"
	"testing"

	"grovehub/services/integration/internal/app/providers"
	contracts "grovehub/services/integration/internal/app/providers/contracts"
	dto "grovehub/services/integration/internal/app/providers/dto"
	mailcontracts "grovehub/services/integration/internal/app/providers/mailprovider/contracts"
	"grovehub/services/integration/internal/app/services/provider/operations/get/strategies/impl"
)

type discoveryProvider struct{}

func (discoveryProvider) Descriptor() dto.Descriptor {
	return dto.Descriptor{ID: "canonical"}
}

type discoveryRegistry struct {
	contracts.Registry
	err error
}

func (r discoveryRegistry) Find(_ string) (providers.Provider, error) {
	return discoveryProvider{}, r.err
}

type discoveryActions struct {
	contracts.ActionRegistry
	id string
}

func (a *discoveryActions) Actions(id string) []dto.Action {
	a.id = id
	return []dto.Action{"mail.send"}
}

type discoveryOAuth struct {
	mailcontracts.OAuthRegistry
	err error
	id  string
}

func (o *discoveryOAuth) Find(id string) (mailcontracts.OAuthStrategy, error) {
	o.id = id
	return nil, o.err
}

func TestProviderDetailsChain(t *testing.T) {
	injected := errors.New("not available")
	for _, tc := range []struct {
		name     string
		findErr  error
		oauthErr error
	}{
		{"unknown provider", injected, nil},
		{"configured provider", nil, nil},
		{"unconfigured OAuth", nil, injected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actions := &discoveryActions{}
			oauth := &discoveryOAuth{err: tc.oauthErr}
			result, err := impl.New(discoveryRegistry{err: tc.findErr}, actions, oauth).Execute(context.Background(), "alias")
			if tc.findErr != nil {
				if !errors.Is(err, tc.findErr) || actions.id != "" || oauth.id != "" {
					t.Fatalf("lookup failure did not stop chain: %v", err)
				}
				return
			}
			if err != nil || result.Provider.ID != "canonical" || result.OAuthConfigured != (tc.oauthErr == nil) || len(result.AvailableActions) != 1 || actions.id != "canonical" || oauth.id != "canonical" {
				t.Fatalf("unexpected provider details: %+v, %v", result, err)
			}
		})
	}
}
