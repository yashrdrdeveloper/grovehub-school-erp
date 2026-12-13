package impl

import (
	"context"
	"errors"
	"time"

	coredatabase "grovehub/libs/core/database"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	apperrors "grovehub/services/audit/internal/app/constants/error"
	constants "grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
	processconstants "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/constants"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process/flows"
	processhelpers "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/helpers"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process/strategies"
	activitymapper "grovehub/services/audit/internal/app/mappers/activity"
	"grovehub/services/audit/internal/app/repository/activity"
	"grovehub/services/audit/internal/app/repository/eventreceipt"
	"grovehub/services/audit/internal/app/repository/rejectedevent"
	eventvalidator "grovehub/services/audit/internal/app/validators/events"
)

// @Strategy
type Processor struct {
	repository activity.Repository
	receipts   eventreceipt.Repository
	unit       coredatabase.UnitOfWork
	rejected   rejection.Repository
	validator  eventvalidator.EventValidator
	mapper     activitymapper.ActivityMapper
}

var _ strategies.ProcessStrategy = (*Processor)(nil)

func New(unit coredatabase.UnitOfWork, repository activity.Repository, receipts eventreceipt.Repository, rejected rejection.Repository, validator eventvalidator.EventValidator, mapper activitymapper.ActivityMapper) strategies.ProcessStrategy {
	return &Processor{unit: unit, repository: repository, receipts: receipts, rejected: rejected, validator: validator, mapper: mapper}
}

func (strategy *Processor) Project(ctx context.Context, state *flows.Process) corepipeline.Outcome[string] {
	entry, err := processhelpers.Project(ctx, state.EventType, state.Message.Payload, strategy.validator, strategy.mapper)
	if errors.Is(err, apperrors.ErrInvalidEvent) {
		return strategy.reject(ctx, state, constants.InvalidEvent, constants.InvalidEventReason, err)
	}
	if err != nil {
		return corepipeline.Fail[string](err)
	}
	state.Entry = entry
	return corepipeline.Next[string]()
}

func (strategy *Processor) VerifyDelivery(ctx context.Context, state *flows.Process) corepipeline.Outcome[string] {
	// A payload cannot establish its own tenant ownership.
	if !strategy.validator.MatchesDelivery(state.Entry, state.Message.Metadata) {
		return strategy.reject(ctx, state, constants.InvalidEvent, constants.InvalidEventReason, apperrors.ErrInvalidEvent)
	}
	return corepipeline.Next[string]()
}

func (strategy *Processor) Persist(ctx context.Context, state *flows.Process) corepipeline.Outcome[string] {
	if utils.IsNull(strategy.unit) || utils.IsNull(strategy.repository) || utils.IsNull(strategy.receipts) {
		return corepipeline.Fail[string](processconstants.ErrRepositoryRequired)
	}
	state.Entry.IngestedAt = time.Now().UTC()
	err := strategy.unit.Run(ctx, func(tx context.Context) error {
		if err := strategy.repository.Insert(tx, state.Entry); err != nil {
			return err
		}
		return strategy.receipts.Create(tx, entity.EventReceipt{ProjectID: state.Entry.ProjectID, TenantID: state.Entry.TenantID,
			SourceEventID: state.Entry.SourceEventID, AuditID: state.Entry.AuditID, ReceivedAt: state.Entry.IngestedAt})
	})
	if errors.Is(err, activity.ErrConflict) || errors.Is(err, eventreceipt.ErrConflict) {
		return strategy.reject(ctx, state, constants.IdentityConflict, constants.IdentityConflictReason, err)
	}

	if err != nil {
		state.Outcome = constants.Retry
		return corepipeline.Fail[string](err)
	}
	state.Outcome = constants.Accepted
	return corepipeline.Return(state.Outcome, false)
}

func (strategy *Processor) reject(ctx context.Context, state *flows.Process, outcome, reason string, original error) corepipeline.Outcome[string] {
	state.Outcome = outcome
	if utils.IsNull(strategy.rejected) {
		return corepipeline.Fail[string](original)
	}
	if err := strategy.rejected.Record(ctx, state.EventType, state.Message.Payload, reason); err != nil {
		return corepipeline.Fail[string](err)
	}
	return corepipeline.Return(outcome, false)
}
