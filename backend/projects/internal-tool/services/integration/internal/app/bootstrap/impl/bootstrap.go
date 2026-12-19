package impl

import (
	"context"
	"net/http"
	"strings"

	identityclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/client/identity"
	platformhelpers "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/adapters/platform/helpers"
	identityadapterimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/adapters/platform/identity/impl"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/bootstrap"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/bootstrap/constants"
	identityclientimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/client/identity/impl"
	identitycontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/controller/integration/identity/restricted"
	identitycontrollerimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/controller/integration/identity/restricted/impl"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/routes"
	identityserviceimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/services/identity/impl"
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformsession "grovehub/libs/platform/session"
)

type runtime struct {
	controller      identitycontroller.IdentityController
	client          identityclient.Client
	verifier        coregateway.WorkloadVerifier
	sessionVerifier platformsession.AccessVerifier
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
	platform, err := identityadapterimpl.NewRemote(platformhelpers.WorkloadConfig{
		Origin: dependencies.Platform.Origin, ProjectID: projectID, KeyID: dependencies.Platform.KeyID,
		Issuer: dependencies.Platform.Issuer, Subject: dependencies.Platform.Subject,
		Audience: dependencies.Platform.Audience, PrivateKey: dependencies.Platform.PrivateKey,
	})
	if err != nil {
		return nil, err
	}
	controller := identitycontrollerimpl.New(identityserviceimpl.New(platform))
	registered := routes.PlatformRoutes(routes.Controllers{Identity: controller})
	mux := http.NewServeMux()
	for _, route := range registered {
		mux.Handle(route.Pattern, route.Handler)
	}
	return &runtime{controller: controller, client: identityclientimpl.New(mux), verifier: dependencies.WorkloadVerifier, sessionVerifier: platform}, nil
}

func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{BuildRuntime: Build}
}
