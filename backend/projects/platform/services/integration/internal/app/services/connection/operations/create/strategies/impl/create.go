package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	coredatabase "grovehub/libs/core/database"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	eventconstants "grovehub/services/integration/internal/app/constants/events"
	"time"

	coreid "grovehub/libs/core/id"
	corepipeline "grovehub/libs/core/pipeline"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	connectionevents "grovehub/services/integration/internal/app/events/producers/connection"
	mapper "grovehub/services/integration/internal/app/mappers/connection"
	providercontracts "grovehub/services/integration/internal/app/providers/contracts"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/create/flows"
	"grovehub/services/integration/internal/app/services/connection/operations/create/strategies"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @Strategy
type createStrategy struct {
	unit       coredatabase.UnitOfWork
	events     connectionevents.ActivityProducer
	mapper     mapper.ConnectionMapper
	validator  connectionvalidator.ConnectionValidator
	repository connectionrepo.ConnectionRepository
	registry   providercontracts.Registry
}

var _ strategies.Strategy = (*createStrategy)(nil)

func New(unit coredatabase.UnitOfWork, events connectionevents.ActivityProducer, repository connectionrepo.ConnectionRepository, registry providercontracts.Registry, validator connectionvalidator.ConnectionValidator, eventMapper mapper.ConnectionMapper) strategies.Strategy {
	return &createStrategy{unit: unit, events: events, repository: repository, registry: registry, validator: validator, mapper: eventMapper}
}

// @ChainOfResponsibility
func (s *createStrategy) Execute(ctx context.Context, tenantID string, input connectiondto.CreateConnection) (connectiondto.Connection, error) {
	state := flows.Create{TenantID: tenantID, Input: input}
	result, _, err := corepipeline.RunService(ctx, &state, s.validate, s.prepare, s.persist)
	return result, err
}

func (s *createStrategy) validate(ctx context.Context, state *flows.Create) corepipeline.Outcome[connectiondto.Connection] {
	if err := connectionhelpers.RequireActorOwnsConnection(ctx, state.Input.OwnerGID); err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}
	_, err := coreannotation.Process(connectionvalidator.CreateInput{TenantID: state.TenantID, Request: state.Input}, s.validator.CreateRules())
	if err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}
	return corepipeline.Next[connectiondto.Connection]()
}

func (s *createStrategy) prepare(_ context.Context, state *flows.Create) corepipeline.Outcome[connectiondto.Connection] {
	provider, err := s.registry.Find(state.Input.Provider)
	if err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}

	id, err := coreid.NewUUIDv7()
	if err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}

	now := time.Now().UTC()
	state.Connection = entity.Connection{
		ID:        id,
		TenantID:  state.TenantID,
		OwnerGID:  state.Input.OwnerGID,
		Provider:  provider.Descriptor().ID,
		Status:    domainconstants.PendingSetup,
		CreatedAt: now,
		UpdatedAt: now,
	}
	return corepipeline.Next[connectiondto.Connection]()
}

func (s *createStrategy) persist(ctx context.Context, state *flows.Create) corepipeline.Outcome[connectiondto.Connection] {
	if err := connectionhelpers.RequireConnectionOwner(ctx, state.TenantID, false); err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}
	err := s.unit.Run(ctx, func(tx context.Context) error {
		if err := s.repository.Create(tx, state.Connection); err != nil {
			return err
		}
		return s.events.RecordActivity(tx, state.Connection, eventconstants.ActivityCreated, state.Connection.CreatedAt)
	})
	if err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}
	return corepipeline.Return(s.mapper.ToResponse(state.Connection), true)
}
