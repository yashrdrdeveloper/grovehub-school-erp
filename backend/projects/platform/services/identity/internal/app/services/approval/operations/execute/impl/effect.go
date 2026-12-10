package impl

import (
	"context"

	coreevents "grovehub/libs/core/events"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/state"
)

// applyEffect records the resource mutation, audit and approval receipt atomically.
// The caller must complete authorization and read-only preflight first.
func (executor *Executor) applyEffect(ctx context.Context, tenantID string, current entity.ApprovalRequest, version int64, apply func(context.Context) error, updated *entity.ApprovalRequest) error {
	return executor.guard.Run(ctx, tenantID, func(effectCtx context.Context) error {
		effectCtx = coreevents.WithCausationID(effectCtx, current.RequestID)
		before, err := executor.snapshot.Read(effectCtx, current)
		if err != nil {
			return err
		}
		if err := apply(effectCtx); err != nil {
			return err
		}
		after, err := executor.snapshot.Read(effectCtx, current)
		if err != nil {
			return err
		}
		finished, err := executor.repository.Now(effectCtx)
		if err != nil {
			return err
		}
		// Never commit an effect after its approval deadline.
		next, err := state.EffectResult(helpers.Snapshot(current), version, kind.Applied, finished)
		if err != nil {
			return err
		}
		if err := executor.audit.Record(effectCtx, current, before, after, finished); err != nil {
			return err
		}
		*updated = helpers.Advance(current, next, finished)
		if err := executor.repository.Advance(effectCtx, current, *updated); err != nil {
			return err
		}
		return executor.events.Record(effectCtx, helpers.EventOperation(current, *updated), &current, *updated)
	})
}
