package impl

import (
	"context"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"strings"

	providerconstants "grovehub/services/integration/internal/app/constants/provider"
	"grovehub/services/integration/internal/app/entity"
)

func (r *WatchRepository) GetGmailByMailbox(ctx context.Context, email string) ([]entity.Connection, error) {
	if err := authorizeMailboxDiscovery(ctx); err != nil {
		return nil, err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	rows := make([]entity.Connection, 0)
	// Provider account addresses are normalized to lowercase during OAuth.
	criteria := entity.Connection{Provider: providerconstants.Gmail, Status: domainconstants.Active, ExternalID: &email}
	err := r.db.WithContext(ctx).Model(&entity.Connection{}).Where(&criteria).Find(&rows).Error
	return rows, err
}
