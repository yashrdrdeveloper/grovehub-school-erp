package impl

import (
	"context"
	integrationidentity "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/identity/internal/app/adapters/integration/identity"
	identityservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/identity/internal/app/services/identity/authentication"
	identityauth "grovehub/services/identity/client/authentication/dto"
)

type service struct{ integration integrationidentity.Adapter }

var _ identityservice.Service = (*service)(nil)

func New(integration integrationidentity.Adapter) identityservice.Service {
	return &service{integration: integration}
}

func (s *service) Login(ctx context.Context, input identityauth.Login) (identityauth.LoginGrant, error) {
	return s.integration.Login(ctx, input)
}
