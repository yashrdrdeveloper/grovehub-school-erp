package impl

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	messagingconstants "grovehub/services/infrastructure/internal/app/constants/domain"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	"grovehub/services/infrastructure/internal/app/entity"
	repositoryconstants "grovehub/services/infrastructure/internal/app/repository/messaging/constants"
	repositoryquery "grovehub/services/infrastructure/internal/app/repository/messaging/constants/query"
)

func (store *messagingRepository) Claim(ctx context.Context, limit int, lease time.Duration) ([]entity.Messaging, error) {
	// Claim is an independent worker transaction that leases a bounded batch.
	if store.db == nil {
		return nil, errorcode.ErrInvalidStore
	}
	if limit <= 0 {
		return nil, nil
	}
	if lease <= 0 {
		lease = repositoryconstants.DefaultClaimLease
	}
	now := time.Now().UTC()
	until := now.Add(lease)
	var entries []entity.Messaging
	err := store.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		table := entity.Messaging{}.TableName()
		if err := tx.Table(table).Clauses(clause.Locking{Strength: repositoryquery.LockStrengthUpdate, Options: repositoryquery.LockOptionSkipLocked}).
			Where(repositoryquery.ClaimableEventsCondition, messagingconstants.MessagingPending, now, messagingconstants.MessagingSending, now).
			Order(repositoryquery.ClaimEventsOrder).Limit(limit).Find(&entries).Error; err != nil {
			return err
		}
		for index := range entries {
			if err := withIdentity(tx.Table(table), entries[index]).
				Updates(map[string]any{repositoryquery.StatusColumn: messagingconstants.MessagingSending, repositoryquery.LeaseUntilColumn: until, repositoryquery.AttemptsColumn: gorm.Expr(repositoryquery.AttemptsIncrementExpression)}).Error; err != nil {
				return err
			}
			entries[index].Attempts++
			entries[index].LeaseUntil = &until
			entries[index].Status = messagingconstants.MessagingSending
		}
		return nil
	})
	return entries, err
}

// withIdentity uses the complete durable event key for every mutation.
func withIdentity(db *gorm.DB, entry entity.Messaging) *gorm.DB {
	return db.Where(repositoryquery.IdentityCondition,
		entry.ScopeLevel, entry.ProjectID, entry.TenantID, entry.EventID)
}
