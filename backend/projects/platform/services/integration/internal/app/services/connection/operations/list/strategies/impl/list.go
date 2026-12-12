package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	mapper "grovehub/services/integration/internal/app/mappers/connection"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/list/flows"
	"grovehub/services/integration/internal/app/services/connection/operations/list/strategies"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @Strategy
type listStrategy struct {
	mapper     mapper.ConnectionMapper
	validator  connectionvalidator.ConnectionValidator
	repository connectionrepo.ConnectionRepository
}

var _ strategies.Strategy = (*listStrategy)(nil)

func New(repository connectionrepo.ConnectionRepository, validator connectionvalidator.ConnectionValidator, eventMapper mapper.ConnectionMapper) strategies.Strategy {
	return &listStrategy{repository: repository, validator: validator, mapper: eventMapper}
}

// @ChainOfResponsibility
func (s *listStrategy) Execute(ctx context.Context, tenantID, ownerGID string) ([]connectiondto.Connection, error) {
	state := flows.List{TenantID: tenantID, OwnerGID: ownerGID}
	result, _, err := corepipeline.RunService(ctx, &state, s.validate, s.load, s.respond)
	return result, err
}

func (s *listStrategy) validate(_ context.Context, state *flows.List) corepipeline.Outcome[[]connectiondto.Connection] {
	_, err := coreannotation.Process(connectionvalidator.PairInput{TenantID: state.TenantID, ResourceID: state.OwnerGID}, s.validator.PairRules())
	if err != nil {
		return corepipeline.Fail[[]connectiondto.Connection](err)
	}
	return corepipeline.Next[[]connectiondto.Connection]()
}

func (s *listStrategy) load(ctx context.Context, state *flows.List) corepipeline.Outcome[[]connectiondto.Connection] {
	if err := connectionhelpers.RequireConnectionOwner(ctx, state.TenantID, false); err != nil {
		return corepipeline.Fail[[]connectiondto.Connection](err)
	}
	if err := connectionhelpers.RequireActorOwnsConnection(ctx, state.OwnerGID); err != nil {
		return corepipeline.Fail[[]connectiondto.Connection](err)
	}
	connections, err := s.repository.List(ctx, state.TenantID, state.OwnerGID)
	if err != nil {
		return corepipeline.Fail[[]connectiondto.Connection](err)
	}
	state.Connections = connections
	return corepipeline.Next[[]connectiondto.Connection]()
}

func (s *listStrategy) respond(_ context.Context, state *flows.List) corepipeline.Outcome[[]connectiondto.Connection] {
	result := make([]connectiondto.Connection, 0, len(state.Connections))
	for _, connection := range state.Connections {
		result = append(result, s.mapper.ToResponse(connection))
	}
	return corepipeline.Return(result, false)
}
