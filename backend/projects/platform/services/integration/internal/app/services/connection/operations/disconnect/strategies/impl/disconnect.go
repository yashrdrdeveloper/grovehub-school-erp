package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	mapper "grovehub/services/integration/internal/app/mappers/connection"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	"grovehub/services/integration/internal/app/services/connection/operations/disconnect/flows"
	"grovehub/services/integration/internal/app/services/connection/operations/disconnect/strategies"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @Strategy
type disconnectStrategy struct {
	mapper     mapper.ConnectionMapper
	validator  connectionvalidator.ConnectionValidator
	repository connectionrepo.ConnectionRepository
}

var _ strategies.Strategy = (*disconnectStrategy)(nil)

func New(repository connectionrepo.ConnectionRepository, validator connectionvalidator.ConnectionValidator, eventMapper mapper.ConnectionMapper) strategies.Strategy {
	return &disconnectStrategy{repository: repository, validator: validator, mapper: eventMapper}
}

// @ChainOfResponsibility
func (s *disconnectStrategy) Execute(ctx context.Context, tenantID, id string) (connectiondto.Connection, error) {
	state := flows.Disconnect{TenantID: tenantID, ID: id}
	result, _, err := corepipeline.RunService(ctx, &state, s.validate, s.persist, s.respond)
	return result, err
}

func (s *disconnectStrategy) validate(_ context.Context, state *flows.Disconnect) corepipeline.Outcome[connectiondto.Connection] {
	_, err := coreannotation.Process(connectionvalidator.PairInput{TenantID: state.TenantID, ResourceID: state.ID}, s.validator.PairRules())
	if err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}
	return corepipeline.Next[connectiondto.Connection]()
}

func (s *disconnectStrategy) persist(ctx context.Context, state *flows.Disconnect) corepipeline.Outcome[connectiondto.Connection] {
	connection, err := s.repository.Disconnect(ctx, state.TenantID, state.ID)
	if err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}
	state.Connection = connection
	return corepipeline.Next[connectiondto.Connection]()
}

func (s *disconnectStrategy) respond(_ context.Context, state *flows.Disconnect) corepipeline.Outcome[connectiondto.Connection] {
	return corepipeline.Return(s.mapper.ToResponse(state.Connection), true)
}
