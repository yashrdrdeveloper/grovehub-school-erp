package mappers

import (
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/approval/operations/changed"
)

func Snapshot(request entity.ApprovalRequest) changed.Snapshot {
	return changed.Snapshot{Status: request.Status, Version: request.Version, CurrentStep: request.CurrentStep, StepCount: request.StepCount, ExpiresAt: request.ExpiresAt}
}
