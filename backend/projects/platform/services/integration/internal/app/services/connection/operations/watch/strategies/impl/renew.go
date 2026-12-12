package impl

import (
	"context"
	"errors"
	"time"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/services/integration/internal/app/entity"
	watchrepo "grovehub/services/integration/internal/app/repository/webhooksubscription"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	watchconstants "grovehub/services/integration/internal/app/services/connection/operations/watch/constants"
	"grovehub/services/integration/internal/app/services/connection/operations/watch/flows"
)

// @ChainOfResponsibility
func (s *watchStrategy) RenewExpiring(ctx context.Context) error {
	if !s.pushConfigured() {
		return nil
	}
	if utils.IsNull(s.watchRepository) {
		return connectionhelpers.ErrPushUnavailable
	}
	s.renewalMu.Lock()
	defer s.renewalMu.Unlock()

	state := flows.Renewal{}
	_, _, err := corepipeline.RunService(ctx, &state, s.loadRenewal, s.renewWatches)
	return err
}

func (s *watchStrategy) loadRenewal(ctx context.Context, state *flows.Renewal) corepipeline.Outcome[struct{}] {
	before := time.Now().UTC().Add(watchconstants.RenewalWindow)
	var rows []entity.Connection
	var err error
	paged, ok := s.watchRepository.(watchrepo.PagedRepository)
	if ok {
		rows, err = paged.ExpiringWatchesAfter(ctx, before, s.renewalCursor, watchconstants.RenewalBatchSize)
	} else {
		rows, err = s.watchRepository.ExpiringWatches(ctx, before)
	}
	if err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	state.Connections = rows
	state.Paged = ok
	return corepipeline.Next[struct{}]()
}

func (s *watchStrategy) renewWatches(ctx context.Context, state *flows.Renewal) corepipeline.Outcome[struct{}] {
	var failures error
	for _, connection := range state.Connections {
		if err := ctx.Err(); err != nil {
			return corepipeline.Fail[struct{}](err)
		}
		if state.Paged {
			s.renewalCursor = connection.ID
		}
		active, err := connectionhelpers.TenantActive(ctx, connection.TenantID)
		if err != nil {
			failures = errors.Join(failures, err)
			continue
		}
		if !active {
			continue
		}
		if _, err := s.Watch(ctx, connection.TenantID, connection.ID); err != nil {
			failures = errors.Join(failures, err)
		}
	}
	if state.Paged && len(state.Connections) < watchconstants.RenewalBatchSize {
		s.renewalCursor = ""
	}
	if failures != nil {
		return corepipeline.Fail[struct{}](failures)
	}
	return corepipeline.Return(struct{}{}, false)
}
