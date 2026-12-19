// Package identity exposes the School Integration Identity capability.
package identity

import (
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/identity"
	implementation "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/identity/impl"
	"grovehub/libs/core/search"
	account "grovehub/services/identity/client/account/dto"
	identityauth "grovehub/services/identity/client/authentication/dto"
	projectcatalog "grovehub/services/identity/client/projectcatalog/dto"
)

type Client = identity.Client

type (
	AccountGetRequest             = account.GetRequest
	AccountCreateRequest          = account.CreateContract
	AccountCreateResult           = account.CreateResult
	Account                       = account.Account
	AccountSearchRequest          = account.SearchRequest
	AccountSearchResult           = search.Result[account.Account]
	CapabilityCatalogRequest      = projectcatalog.Request
	CapabilityCatalogResult       = projectcatalog.Result
	CapabilityRegisterContract    = projectcatalog.RegisterContract
	CapabilityActivationRequest   = projectcatalog.ActivationRequest
	CapabilityActivationResult    = projectcatalog.ActivationResult
	CapabilityActivationContract  = projectcatalog.ActivateContract
	CapabilityEntitlementRequest  = projectcatalog.EntitlementRequest
	CapabilityEntitlementResult   = projectcatalog.EntitlementResult
	CapabilityEntitlementContract = projectcatalog.EntitlementContract
	CapabilityProvisionRequest    = projectcatalog.ProvisionRequest
	CapabilityProvisionResult     = projectcatalog.ProvisionResult
	CapabilityProvisionContract   = projectcatalog.ProvisionContract
	AuthenticationLoginRequest    = identityauth.LoginRequest
	AuthenticationLoginGrant      = identityauth.LoginGrant
)

var New = implementation.New
