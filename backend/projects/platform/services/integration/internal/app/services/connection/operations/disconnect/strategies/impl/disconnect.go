package impl

import (
	"context"
	coredatabase "grovehub/libs/core/database"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	eventconstants "grovehub/services/integration/internal/app/constants/events"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	connectionevents "grovehub/services/integration/internal/app/events/producers/connection"
	mapper "grovehub/services/integration/internal/app/mappers/connection"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	oauthcredentialrepo "grovehub/services/integration/internal/app/repository/oauthcredential"
	oauthstaterepo "grovehub/services/integration/internal/app/repository/oauthstate"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/disconnect/flows"
	"grovehub/services/integration/internal/app/services/connection/operations/disconnect/strategies"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @Strategy
type disconnectStrategy struct {
	unit        coredatabase.UnitOfWork
	events      connectionevents.ActivityProducer
	credentials oauthcredentialrepo.Repository
	states      oauthstaterepo.Repository
	mapper      mapper.ConnectionMapper
	validator   connectionvalidator.ConnectionValidator
	repository  connectionrepo.ConnectionRepository
}

var _ strategies.Strategy = (*disconnectStrategy)(nil)

func New(unit coredatabase.UnitOfWork, events connectionevents.ActivityProducer, repository connectionrepo.ConnectionRepository, credentials oauthcredentialrepo.Repository, states oauthstaterepo.Repository, validator connectionvalidator.ConnectionValidator, eventMapper mapper.ConnectionMapper) strategies.Strategy {
	return &disconnectStrategy{unit: unit, events: events, repository: repository, credentials: credentials, states: states, validator: validator, mapper: eventMapper}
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
	if err := connectionhelpers.RequireConnectionOwner(ctx, state.TenantID, false); err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}
	var connection entity.Connection
	err := s.unit.Run(ctx, func(tx context.Context) error {
		current, err := s.repository.Get(tx, state.TenantID, state.ID)
		if err != nil {
			return err
		}
		if err := connectionhelpers.RequireActorOwnsConnection(tx, current.OwnerGID); err != nil {
			return err
		}
		var changed bool
		connection, changed, err = s.repository.Disconnect(tx, state.TenantID, state.ID)
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		if err := s.credentials.DeleteByConnection(tx, state.ID); err != nil {
			return err
		}
		if err := s.states.DeleteByConnection(tx, state.ID); err != nil {
			return err
		}
		return s.events.RecordActivity(tx, connection, eventconstants.ActivityDisconnected, connection.UpdatedAt)
	})
	if err != nil {
		return corepipeline.Fail[connectiondto.Connection](err)
	}
	state.Connection = connection
	return corepipeline.Next[connectiondto.Connection]()
}

func (s *disconnectStrategy) respond(_ context.Context, state *flows.Disconnect) corepipeline.Outcome[connectiondto.Connection] {
	return corepipeline.Return(s.mapper.ToResponse(state.Connection), true)
}
