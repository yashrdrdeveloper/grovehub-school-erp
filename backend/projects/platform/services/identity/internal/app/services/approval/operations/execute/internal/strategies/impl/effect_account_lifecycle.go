package impl

import (
	"context"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/services/account/operations/transition"
	"grovehub/services/identity/internal/app/services/authorization"
)

// prepareAccountLifecycle selects the typed account effect without mutating state.
func (strategy *Effect) prepareAccountLifecycle(intent dto.LifecycleIntent) (func(context.Context) error, error) {
	if utils.IsNull(strategy.effects.AccountLifecycle) {
		return nil, authorization.ErrUnavailable
	}
	return func(tx context.Context) error {
		_, err := strategy.effects.AccountLifecycle.Execute(tx, transition.Request{AccountID: intent.TargetID, Action: intent.Action, Version: intent.Version})
		return err
	}, nil
}
