package impl

import (
	"context"
	"encoding/json"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	providerdto "grovehub/services/integration/internal/app/adapters/dto"
	mailcapability "grovehub/services/integration/internal/app/adapters/mail"
	mailconstants "grovehub/services/integration/internal/app/adapters/mail/constants"
	"grovehub/services/integration/internal/app/constants/authorization"
	dto "grovehub/services/integration/internal/app/dto/connection"
	service "grovehub/services/integration/internal/app/services/connection"
	helpers "grovehub/services/integration/internal/app/services/connection/helpers"
)

// tenantService is the production boundary for direct clients, controllers,
// callbacks and scheduled workers. Every operation is explicitly forwarded.
type tenantService struct {
	base   service.ConnectionService
	lookup session.TenantStateLookup
}

var _ service.ConnectionService = (*tenantService)(nil)

func WithTenantState(base service.ConnectionService, lookup session.TenantStateLookup) service.ConnectionService {
	return &tenantService{base: base, lookup: lookup}
}
func (s *tenantService) context(ctx context.Context) context.Context {
	return helpers.WithTenantState(ctx, s.lookup)
}
func (s *tenantService) scope(ctx context.Context, tenant, workloadCapability string) (context.Context, error) {
	if s.base == nil || s.lookup == nil {
		return ctx, helpers.ErrConnectionInactive
	}
	ctx = s.context(ctx)
	if _, authenticated := session.PrincipalFrom(ctx); !authenticated {
		execution, verified := scope.From(ctx)
		if workloadCapability == "" || !verified || scope.ValidateExecution(execution) != nil ||
			execution.Target.Level != scope.Tenant || execution.Target.TenantID != tenant ||
			execution.Capability != workloadCapability ||
			(execution.PrincipalType != scope.Workload && execution.PrincipalType != scope.System) {
			return ctx, helpers.ErrConnectionInactive
		}
	}
	_, err := helpers.RequireTenantGeneration(ctx, tenant)
	return ctx, err
}
func (s *tenantService) Create(ctx context.Context, tenant string, input dto.CreateConnection) (dto.Connection, error) {
	ctx, err := s.scope(ctx, tenant, "")
	if err != nil {
		return dto.Connection{}, err
	}
	return s.base.Create(ctx, tenant, input)
}
func (s *tenantService) Get(ctx context.Context, tenant, id string) (dto.Connection, error) {
	ctx, err := s.scope(ctx, tenant, "")
	if err != nil {
		return dto.Connection{}, err
	}
	return s.base.Get(ctx, tenant, id)
}
func (s *tenantService) List(ctx context.Context, tenant, owner string) ([]dto.Connection, error) {
	ctx, err := s.scope(ctx, tenant, "")
	if err != nil {
		return nil, err
	}
	return s.base.List(ctx, tenant, owner)
}
func (s *tenantService) Disconnect(ctx context.Context, tenant, id string) (dto.Connection, error) {
	ctx, err := s.scope(ctx, tenant, "")
	if err != nil {
		return dto.Connection{}, err
	}
	return s.base.Disconnect(ctx, tenant, id)
}
func (s *tenantService) BeginOAuth(ctx context.Context, tenant, id string) (dto.OAuthStart, error) {
	ctx, err := s.scope(ctx, tenant, "")
	if err != nil {
		return dto.OAuthStart{}, err
	}
	return s.base.BeginOAuth(ctx, tenant, id)
}
func (s *tenantService) FinishOAuth(ctx context.Context, provider, code, state string) (dto.OAuthCompletion, error) {
	return s.base.FinishOAuth(s.context(ctx), provider, code, state)
}
func (s *tenantService) RunTest(ctx context.Context, tenant, id, direction string) (dto.ConnectionTest, error) {
	ctx, err := s.scope(ctx, tenant, "")
	if err != nil {
		return dto.ConnectionTest{}, err
	}
	return s.base.RunTest(ctx, tenant, id, direction)
}
func (s *tenantService) ListTests(ctx context.Context, tenant, id string) ([]dto.ConnectionTest, error) {
	ctx, err := s.scope(ctx, tenant, "")
	if err != nil {
		return nil, err
	}
	return s.base.ListTests(ctx, tenant, id)
}
func (s *tenantService) Watch(ctx context.Context, tenant, id string) (dto.Watch, error) {
	ctx, err := s.scope(ctx, tenant, "")
	if err != nil {
		return dto.Watch{}, err
	}
	return s.base.Watch(ctx, tenant, id)
}
func (s *tenantService) ProcessPush(ctx context.Context, n mailcapability.PushNotification) error {
	return s.base.ProcessPush(s.context(ctx), n)
}
func (s *tenantService) RenewExpiring(ctx context.Context) error {
	return s.base.RenewExpiring(s.context(ctx))
}
func (s *tenantService) ExecuteAction(ctx context.Context, tenant, id string, action providerdto.Action, input json.RawMessage) (any, error) {
	if _, authenticated := session.PrincipalFrom(ctx); !authenticated && action != mailconstants.MailSend {
		return nil, helpers.ErrConnectionInactive
	}
	ctx, err := s.scope(ctx, tenant, authorization.SystemMailCapability)
	if err != nil {
		return nil, err
	}
	return s.base.ExecuteAction(ctx, tenant, id, action, input)
}
func (s *tenantService) ExecuteSystemMail(ctx context.Context, tenant string, input json.RawMessage) (any, error) {
	ctx, err := s.scope(ctx, tenant, authorization.SystemMailCapability)
	if err != nil {
		return nil, err
	}
	return s.base.ExecuteSystemMail(ctx, tenant, input)
}
func (s *tenantService) SendSystemMail(ctx context.Context, tenant string, input dto.SystemMailRequest) (dto.SystemMailReceipt, error) {
	ctx, err := s.scope(ctx, tenant, authorization.SystemMailCapability)
	if err != nil {
		return dto.SystemMailReceipt{}, err
	}
	return s.base.SendSystemMail(ctx, tenant, input)
}
func (s *tenantService) ConfigureSystemMailSender(ctx context.Context, tenant, id string) error {
	actor, authenticated := session.PrincipalFrom(ctx)
	if !authenticated || !actor.Admin {
		return helpers.ErrConnectionInactive
	}
	ctx, err := s.scope(ctx, tenant, "")
	if err != nil {
		return err
	}
	return s.base.ConfigureSystemMailSender(ctx, tenant, id)
}
