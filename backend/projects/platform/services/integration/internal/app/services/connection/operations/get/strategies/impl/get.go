package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	mapper "grovehub/services/integration/internal/app/mappers/connection"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/get/flows"
	"grovehub/services/integration/internal/app/services/connection/operations/get/strategies"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @Strategy
type getStrategy struct {
	mapper     mapper.ConnectionMapper
	validator  connectionvalidator.ConnectionValidator
	repository connectionrepo.ConnectionRepository
}

var _ strategies.Strategy = (*getStrategy)(nil)

func New(repository connectionrepo.ConnectionRepository, validator connectionvalidator.ConnectionValidator, eventMapper mapper.ConnectionMapper) strategies.Strategy {
	return &getStrategy{repository: repository, validator: validator, mapper: eventMapper}
}

// @ChainOfResponsibility
func (s *getStrategy) Execute(ctx context.Context, tenantID, id string) (connectiondto.Connection, error) {
	state := flows.Get{TenantID: tenantID, ID: id}
	result, _, err := corepipeline.RunService(ctx, &state, s.validate, s.load, s.respond)
	return result, err
}

func (s *getStrategy) validate(_ context.Context, state *flows.Get) corepipeline.Outcome[connectiondto.Connection] {
	_, err := coreannotation.Process(connectionvalidator.PairInput{TenantID: state.TenantID, ResourceID: state.ID}, s.validator.PairRules())
	if err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}
	return corepipeline.Next[connectiondto.Connection]()
}

func (s *getStrategy) load(ctx context.Context, state *flows.Get) corepipeline.Outcome[connectiondto.Connection] {
	if err := connectionhelpers.RequireConnectionOwner(ctx, state.TenantID, false); err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}
	connection, err := s.repository.Get(ctx, state.TenantID, state.ID)
	if err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}
	if err := connectionhelpers.RequireActorOwnsConnection(ctx, connection.OwnerGID); err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}
	state.Connection = connection
	return corepipeline.Next[connectiondto.Connection]()
}

func (s *getStrategy) respond(_ context.Context, state *flows.Get) corepipeline.Outcome[connectiondto.Connection] {
	return corepipeline.Return(s.mapper.ToResponse(state.Connection), false)
}
