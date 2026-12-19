package impl

import (
	"context"
	"net/http"
	"strings"

	identityclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/client/identity"
	registryclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/client/registry"
	platformauditimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/audit/impl"
	platformhelpers "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/helpers"
	identityadapterimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/identity/impl"
	registryadapterimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/registry/impl"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/bootstrap"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/bootstrap/constants"
	auditclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/audit"
	auditclientimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/audit/impl"
	identityclientimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/identity/impl"
	registryclientimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/registry/impl"
	auditcontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/audit/restricted"
	auditcontrollerimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/audit/restricted/impl"
	identityaccountcontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/identity/account/restricted"
	identityaccountcontrollerimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/identity/account/restricted/impl"
	identityauthcontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/identity/authentication/restricted"
	identityauthcontrollerimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/identity/authentication/restricted/impl"
	identitycatalogcontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/identity/projectcatalog/restricted"
	identitycatalogcontrollerimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/identity/projectcatalog/restricted/impl"
	registrycontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/registry/restricted"
	registrycontrollerimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/registry/restricted/impl"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/routes"
	auditserviceimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/audit/impl"
	identityaccountserviceimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/identity/account/impl"
	identityauthserviceimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/identity/authentication/impl"
	identitycatalogserviceimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/identity/projectcatalog/impl"
	registryserviceimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/registry/impl"
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformsession "grovehub/libs/platform/session"
)

type runtime struct {
	controller                auditcontroller.IntegrationAuditController
	identityAccountController identityaccountcontroller.AccountController
	identityAuthController    identityauthcontroller.AuthenticationController
	identityCatalogController identitycatalogcontroller.ProjectCatalogController
	registryController        registrycontroller.RegistryController
	client                    auditclient.Client
	identity                  identityclient.Client
	registry                  registryclient.Client
	verifier                  coregateway.WorkloadVerifier
	sessionVerifier           platformsession.AccessVerifier
}

var _ bootstrap.Runtime = (*runtime)(nil)

func Build(ctx context.Context, dependencies bootstrap.Dependencies) (bootstrap.Runtime, error) {
	if ctx == nil {
		return nil, platformbootstrap.ErrContextRequired
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if dependencies.WorkloadVerifier == nil {
		return nil, constants.ErrWorkloadVerifierRequired
	}
	projectID := strings.TrimSpace(dependencies.Platform.ProjectID)
	platform, err := platformauditimpl.NewRemote(platformhelpers.WorkloadConfig{
		Origin: dependencies.Platform.Origin, ProjectID: projectID,
		KeyID:  dependencies.Platform.KeyID,
		Issuer: dependencies.Platform.Issuer, Subject: dependencies.Platform.Subject,
		Audience: dependencies.Platform.Audience, PrivateKey: dependencies.Platform.PrivateKey,
	})
	if err != nil {
		return nil, err
	}
	controller := auditcontrollerimpl.New(auditserviceimpl.New(platform, projectID))
	identity, err := identityadapterimpl.NewRemote(platformhelpers.WorkloadConfig{
		Origin: dependencies.Platform.Origin, ProjectID: projectID, KeyID: dependencies.Platform.KeyID,
		Issuer: dependencies.Platform.Issuer, Subject: dependencies.Platform.Subject,
		Audience: dependencies.Platform.Audience, PrivateKey: dependencies.Platform.PrivateKey,
	})
	if err != nil {
		return nil, err
	}
	registry, err := registryadapterimpl.NewRemote(platformhelpers.WorkloadConfig{
		Origin: dependencies.Platform.Origin, ProjectID: projectID, KeyID: dependencies.Platform.KeyID,
		Issuer: dependencies.Platform.Issuer, Subject: dependencies.Platform.Subject,
		Audience: dependencies.Platform.Audience, PrivateKey: dependencies.Platform.PrivateKey,
	})
	if err != nil {
		return nil, err
	}
	identityAccountController := identityaccountcontrollerimpl.New(identityaccountserviceimpl.New(identity))
	identityAuthController := identityauthcontrollerimpl.New(identityauthserviceimpl.New(identity))
	identityCatalogController := identitycatalogcontrollerimpl.New(identitycatalogserviceimpl.New(identity))
	registryController := registrycontrollerimpl.New(registryserviceimpl.New(registry, projectID))
	registered := routes.PlatformRoutes(routes.Controllers{
		Audit: controller, IdentityAccount: identityAccountController, IdentityAuthentication: identityAuthController,
		IdentityProjectCatalog: identityCatalogController, Registry: registryController,
	})
	mux := http.NewServeMux()
	for _, route := range registered {
		mux.Handle(route.Pattern, route.Handler)
	}
	return &runtime{
		controller:                controller,
		identityAccountController: identityAccountController, identityAuthController: identityAuthController,
		identityCatalogController: identityCatalogController,
		registryController:        registryController,
		client:                    auditclientimpl.New(mux), identity: identityclientimpl.New(mux), registry: registryclientimpl.New(mux),
		verifier: dependencies.WorkloadVerifier, sessionVerifier: identity,
	}, nil
}

func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{BuildRuntime: Build}
}
