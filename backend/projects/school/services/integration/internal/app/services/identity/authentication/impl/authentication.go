package impl

import authentication "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/identity/authentication"

import (
	"context"
	platformidentity "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/identity"
	identityauth "grovehub/services/identity/client/authentication/dto"
)

type service struct{ platform platformidentity.Adapter }

var _ authentication.Service = (*service)(nil)

func New(platform platformidentity.Adapter) authentication.Service {
	return &service{platform: platform}
}

func (s *service) Login(ctx context.Context, input identityauth.Login) (identityauth.LoginGrant, error) {
	return s.platform.Login(ctx, input)
}
