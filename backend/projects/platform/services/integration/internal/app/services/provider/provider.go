package provider

import (
	get "grovehub/services/integration/internal/app/services/provider/operations/get"
	list "grovehub/services/integration/internal/app/services/provider/operations/list"
)

type ProviderService interface {
	list.ListOperation
	get.GetOperation
}
