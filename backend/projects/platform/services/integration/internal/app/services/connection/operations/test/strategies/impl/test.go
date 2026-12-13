package impl

import (
	"context"
	"encoding/json"
	"errors"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"time"

	"github.com/google/uuid"

	coreannotation "grovehub/libs/core/annotation"
	coredatabase "grovehub/libs/core/database"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	connectionconstants "grovehub/services/integration/internal/app/constants/domain"
	eventconstants "grovehub/services/integration/internal/app/constants/events"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	connectionevents "grovehub/services/integration/internal/app/events/producers/connection"
	mapper "grovehub/services/integration/internal/app/mappers/connection"
	providercontracts "grovehub/services/integration/internal/app/providers/contracts"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	repositoryconstants "grovehub/services/integration/internal/app/repository/connection/constants"
	connectiontestrepo "grovehub/services/integration/internal/app/repository/connectiontest"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	oauth "grovehub/services/integration/internal/app/services/connection/operations/oauth"
	"grovehub/services/integration/internal/app/services/connection/operations/test/flows"
	teststrategies "grovehub/services/integration/internal/app/services/connection/operations/test/strategies"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @Strategy
type testStrategy struct {
	unit       coredatabase.UnitOfWork
	events     connectionevents.ActivityProducer
	tests      connectiontestrepo.Repository
	mapper     mapper.ConnectionMapper
	repository connectionrepo.ConnectionRepository
	actions    providercontracts.ActionRegistry
	tokens     oauth.TokenProvider
	validator  connectionvalidator.ConnectionValidator
}

var _ teststrategies.Strategy = (*testStrategy)(nil)

func New(unit coredatabase.UnitOfWork, events connectionevents.ActivityProducer, repository connectionrepo.ConnectionRepository, tests connectiontestrepo.Repository, actions providercontracts.ActionRegistry, tokens oauth.TokenProvider, eventMapper mapper.ConnectionMapper, validator connectionvalidator.ConnectionValidator) teststrategies.Strategy {
	return &testStrategy{unit: unit, events: events, repository: repository, tests: tests, actions: actions, tokens: tokens, mapper: eventMapper, validator: validator}
}

// @ChainOfResponsibility
func (s *testStrategy) RunTest(ctx context.Context, tenantID, id, direction string) (connectiondto.ConnectionTest, error) {
	state := flows.RunTest{TenantID: tenantID, ID: id, Direction: direction}
	result, _, err := corepipeline.RunService(ctx, &state, s.loadConnection, s.prepareTest, s.executeProbe, s.persistTest)
	return result, err
}

func (s *testStrategy) loadConnection(ctx context.Context, state *flows.RunTest) corepipeline.Outcome[connectiondto.ConnectionTest] {
	if err := connectionhelpers.RequireConnectionOwner(ctx, state.TenantID, false); err != nil {
		return corepipeline.Fail[connectiondto.ConnectionTest](err)
	}
	if utils.IsNull(s) || utils.IsNull(s.repository) {
		return corepipeline.Fail[connectiondto.ConnectionTest](providerhelpers.ErrProviderUnavailable)
	}
	connection, err := s.repository.Get(ctx, state.TenantID, state.ID)
	if err != nil {
		return corepipeline.Fail[connectiondto.ConnectionTest](err)
	}
	if err := connectionhelpers.RequireActorOwnsConnection(ctx, connection.OwnerGID); err != nil {
		return corepipeline.Fail[connectiondto.ConnectionTest](err)
	}
	state.Connection = connection
	return corepipeline.Next[connectiondto.ConnectionTest]()
}

func (s *testStrategy) prepareTest(ctx context.Context, state *flows.RunTest) corepipeline.Outcome[connectiondto.ConnectionTest] {
	if state.Connection.Status != connectionconstants.Active || state.Connection.ExternalID == nil {
		return corepipeline.Fail[connectiondto.ConnectionTest](connectionhelpers.ErrConnectionInactive)
	}
	if utils.IsNull(s.validator) || utils.IsNull(s.unit) || utils.IsNull(s.events) || utils.IsNull(s.tests) || utils.IsNull(s.mapper) || utils.IsNull(s.tokens) {
		return corepipeline.Fail[connectiondto.ConnectionTest](providerhelpers.ErrProviderUnavailable)
	}
	generation, err := connectionhelpers.RequireTenantGeneration(ctx, state.Connection.TenantID)
	if err != nil {
		return corepipeline.Fail[connectiondto.ConnectionTest](err)
	}
	input, err := coreannotation.Process(connectionvalidator.TestInput{TenantID: state.TenantID, ResourceID: state.ID, Direction: state.Direction}, s.validator.TestRules())
	if err != nil {
		return corepipeline.Fail[connectiondto.ConnectionTest](err)
	}
	state.Direction = input.Direction
	action := connectionhelpers.ProbeAction(state.Direction)
	state.Generation = generation
	state.Action = action
	state.Test = entity.ConnectionTest{
		ID:           uuid.NewString(),
		ConnectionID: state.ID,
		Direction:    state.Direction,
		Status:       connectionconstants.TestSuccess,
		StartedAt:    time.Now().UTC(),
	}
	state.Payload = json.RawMessage("{}")
	if state.Direction == connectionconstants.DirectionOutbound {
		state.Payload, state.ProbeError = json.Marshal(maildto.Send{
			To:      []string{*state.Connection.ExternalID},
			Subject: "GrooveHub Connection Test",
			Body:    maildto.Body{Text: "This email verifies that the connected provider accepts outgoing mail. Test ID: " + state.Test.ID},
		})
	}
	return corepipeline.Next[connectiondto.ConnectionTest]()
}

func (s *testStrategy) executeProbe(ctx context.Context, state *flows.RunTest) corepipeline.Outcome[connectiondto.ConnectionTest] {
	if state.ProbeError != nil {
		return corepipeline.Next[connectiondto.ConnectionTest]()
	}
	token, err := s.tokens.ValidProviderToken(ctx, state.ID, state.Connection.Provider)
	if err != nil {
		state.ProbeError = err
		return corepipeline.Next[connectiondto.ConnectionTest]()
	}
	if s.actions == nil {
		state.ProbeError = providerhelpers.ErrProviderUnavailable
		return corepipeline.Next[connectiondto.ConnectionTest]()
	}
	if token.AccessToken == "" {
		state.ProbeError = errors.New(errorconstants.ProviderTokenMissingMessage)
		return corepipeline.Next[connectiondto.ConnectionTest]()
	}
	if err := connectionhelpers.RequireSameGeneration(ctx, state.Connection.TenantID, state.Generation); err != nil {
		return corepipeline.Fail[connectiondto.ConnectionTest](err)
	}
	_, state.ProbeError = s.actions.Execute(ctx, providerdto.Session{
		ConnectionID: state.ID,
		ProviderID:   state.Connection.Provider,
		AccessToken:  token.AccessToken,
	}, state.Action, state.Payload)
	return corepipeline.Next[connectiondto.ConnectionTest]()
}

func (s *testStrategy) persistTest(ctx context.Context, state *flows.RunTest) corepipeline.Outcome[connectiondto.ConnectionTest] {
	if state.ProbeError != nil {
		state.Test.Status = connectionconstants.TestFailed
		state.Test.Detail = "Provider connection test failed; upstream details redacted"
	} else if state.Direction == connectionconstants.DirectionInbound {
		state.Test.Detail = "Provider mailbox read capability verified; inbound delivery not verified"
	} else {
		state.Test.Detail = "Provider accepted self-addressed test message; delivery not confirmed"
	}
	state.Test.CompletedAt = time.Now().UTC()
	err := s.unit.Run(ctx, func(tx context.Context) error {
		if err := s.tests.Create(tx, state.Test); err != nil {
			return err
		}
		if err := s.repository.UpdateTestSummary(tx, state.ID, state.Test.Status, state.Test.CompletedAt); err != nil {
			return err
		}
		return s.events.RecordActivity(tx, state.Connection, eventconstants.ActivityTested, state.Test.CompletedAt)
	})
	if err != nil {
		return corepipeline.Fail[connectiondto.ConnectionTest](err)
	}
	return corepipeline.Return(s.mapper.TestToResponse(state.Test), true)
}

// @ChainOfResponsibility
func (s *testStrategy) ListTests(ctx context.Context, tenantID, id string) ([]connectiondto.ConnectionTest, error) {
	state := flows.ListTests{TenantID: tenantID, ID: id}
	result, _, err := corepipeline.RunService(ctx, &state, s.authorizeList, s.loadTests, s.respondTests)
	return result, err
}

func (s *testStrategy) authorizeList(ctx context.Context, state *flows.ListTests) corepipeline.Outcome[[]connectiondto.ConnectionTest] {
	if err := connectionhelpers.RequireConnectionOwner(ctx, state.TenantID, false); err != nil {
		return corepipeline.Fail[[]connectiondto.ConnectionTest](err)
	}
	if utils.IsNull(s) || utils.IsNull(s.repository) {
		return corepipeline.Fail[[]connectiondto.ConnectionTest](providerhelpers.ErrProviderUnavailable)
	}
	connection, err := s.repository.Get(ctx, state.TenantID, state.ID)
	if err != nil {
		return corepipeline.Fail[[]connectiondto.ConnectionTest](err)
	}
	if err := connectionhelpers.RequireActorOwnsConnection(ctx, connection.OwnerGID); err != nil {
		return corepipeline.Fail[[]connectiondto.ConnectionTest](err)
	}
	if utils.IsNull(s.validator) || utils.IsNull(s.tests) || utils.IsNull(s.mapper) {
		return corepipeline.Fail[[]connectiondto.ConnectionTest](providerhelpers.ErrProviderUnavailable)
	}
	if _, err := coreannotation.Process(connectionvalidator.PairInput{TenantID: state.TenantID, ResourceID: state.ID}, s.validator.ListTestsRules()); err != nil {
		return corepipeline.Fail[[]connectiondto.ConnectionTest](err)
	}
	return corepipeline.Next[[]connectiondto.ConnectionTest]()
}

func (s *testStrategy) loadTests(ctx context.Context, state *flows.ListTests) corepipeline.Outcome[[]connectiondto.ConnectionTest] {
	rows, err := s.tests.ListByConnection(ctx, state.ID, repositoryconstants.TestListLimit)
	if err != nil {
		return corepipeline.Fail[[]connectiondto.ConnectionTest](err)
	}
	state.Tests = rows
	return corepipeline.Next[[]connectiondto.ConnectionTest]()
}

func (s *testStrategy) respondTests(_ context.Context, state *flows.ListTests) corepipeline.Outcome[[]connectiondto.ConnectionTest] {
	result := make([]connectiondto.ConnectionTest, 0, len(state.Tests))
	for _, test := range state.Tests {
		result = append(result, s.mapper.TestToResponse(test))
	}
	return corepipeline.Return(result, false)
}
