package provider

import (
	"context"
	providerresponse "grovehub/services/integration/internal/app/dto/provider"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
)

type ProviderService interface {
	Providers(ctx context.Context) []providerdto.Descriptor
	Provider(ctx context.Context, id string) (providerresponse.ProviderDetails, error)
}
