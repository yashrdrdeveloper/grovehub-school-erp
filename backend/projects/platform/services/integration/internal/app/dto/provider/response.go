package provider

import (
	providerdto "grovehub/services/integration/internal/app/adapters/dto"
)

type ProviderDetails struct {
	Provider         providerdto.Descriptor `json:"provider"`
	AvailableActions []providerdto.Action   `json:"availableActions"`
	OAuthConfigured  bool                   `json:"oauthConfigured"`
}
