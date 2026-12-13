package impl

import (
	"context"
	"time"

	"github.com/google/uuid"

	coreannotation "grovehub/libs/core/annotation"
	coredatabase "grovehub/libs/core/database"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	"grovehub/services/audit/internal/app/constants/events"
	dto "grovehub/services/audit/internal/app/dto/replay"
	"grovehub/services/audit/internal/app/entity"
	processhelpers "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/helpers"
	activitymapper "grovehub/services/audit/internal/app/mappers/activity"
	"grovehub/services/audit/internal/app/repository/activity"
	"grovehub/services/audit/internal/app/repository/eventreceipt"
	replayrepo "grovehub/services/audit/internal/app/repository/replayrun"
	"grovehub/services/audit/internal/app/services/replay/operations/replay/flows"
	"grovehub/services/audit/internal/app/services/replay/operations/replay/strategies"
	eventvalidator "grovehub/services/audit/internal/app/validators/events"
	validator "grovehub/services/audit/internal/app/validators/replay"
	"grovehub/services/audit/internal/app/validators/replay/constants"
)

// @Strategy
type Replayer struct {
	unit       coredatabase.UnitOfWork
	source     messaging.ReplaySource
	activities activity.Repository
	receipts   eventreceipt.Repository
	runs       replayrepo.Repository
	validator  validator.ReplayValidator
	events     eventvalidator.EventValidator
	mapper     activitymapper.ActivityMapper
}

var _ strategies.ReplayStrategy = (*Replayer)(nil)

func New(unit coredatabase.UnitOfWork, source messaging.ReplaySource, activities activity.Repository, receipts eventreceipt.Repository, runs replayrepo.Repository, rules validator.ReplayValidator, events eventvalidator.EventValidator, mapper activitymapper.ActivityMapper) strategies.ReplayStrategy {
	return &Replayer{unit: unit, source: source, activities: activities, receipts: receipts, runs: runs, validator: rules, events: events, mapper: mapper}
}

func (strategy *Replayer) Prepare(ctx context.Context, state *flows.Replay) corepipeline.Outcome[dto.Result] {
	if utils.IsNull(ctx) || utils.IsNull(strategy.unit) || utils.IsNull(strategy.source) ||
		utils.IsNull(strategy.activities) || utils.IsNull(strategy.receipts) || utils.IsNull(strategy.runs) ||
		utils.IsNull(strategy.validator) || utils.IsNull(strategy.events) || utils.IsNull(strategy.mapper) || coredatabase.TransactionActive(ctx) {
		return corepipeline.Fail[dto.Result](constants.ErrInvalid)
	}
	validated, err := coreannotation.Process(state.Request, strategy.validator.ReplayRules())
	if err != nil {
		return corepipeline.Fail[dto.Result](err)
	}
	state.Request = validated
	return corepipeline.Next[dto.Result]()
}

func (strategy *Replayer) Resolve(ctx context.Context, state *flows.Replay) corepipeline.Outcome[dto.Result] {
	input := state.Request
	event, err := strategy.source.Published(ctx, input.ProjectID, input.TenantID, input.EventID)
	if err != nil {
		return corepipeline.Fail[dto.Result](err)
	}
	if event.Topic != events.ActivityTopic || event.EventID != input.EventID {
		return corepipeline.Fail[dto.Result](constants.ErrInvalid)
	}

	entry, err := processhelpers.Project(ctx, strategy.events.DeliveryType(event.Metadata), event.Payload, strategy.events, strategy.mapper)
	if err != nil || entry.ProjectID != input.ProjectID || entry.TenantID != input.TenantID ||
		entry.SourceEventID != input.EventID || !strategy.events.MatchesDelivery(entry, event.Metadata) {
		return corepipeline.Fail[dto.Result](constants.ErrInvalid)
	}
	state.Entry = entry
	state.Result = dto.Result{EventID: input.EventID, AuditID: entry.AuditID, Operation: entry.Operation}
	if !input.Apply {
		return corepipeline.Return(state.Result, false)
	}
	return corepipeline.Next[dto.Result]()
}

func (strategy *Replayer) Apply(ctx context.Context, state *flows.Replay) corepipeline.Outcome[dto.Result] {
	input := state.Request
	replayID := uuid.NewString()
	state.Entry.IngestedAt = time.Now().UTC()
	err := strategy.unit.Run(ctx, func(tx context.Context) error {
		if err := strategy.activities.Insert(tx, state.Entry); err != nil {
			return err
		}
		if err := strategy.receipts.Create(tx, entity.EventReceipt{ProjectID: state.Entry.ProjectID, TenantID: state.Entry.TenantID,
			SourceEventID: state.Entry.SourceEventID, AuditID: state.Entry.AuditID, ReceivedAt: state.Entry.IngestedAt}); err != nil {
			return err
		}
		return strategy.runs.Insert(tx, entity.ReplayRun{
			ReplayID: replayID, ProjectID: input.ProjectID, TenantID: input.TenantID,
			SourceEventID: input.EventID, AuditID: state.Entry.AuditID, OperatorLabel: input.OperatorLabel,
		})
	})
	if err != nil {
		return corepipeline.Fail[dto.Result](err)
	}
	state.Result.Applied = true
	state.Result.ReplayID = replayID
	return corepipeline.Return(state.Result, false)
}
