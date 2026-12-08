// Package impl owns all Infrastructure messaging SQL; libs/core stays SQL-free.
package impl

import (
	"context"
	"errors"
	coreannotation "grovehub/libs/core/annotation"
	messagingconstants "grovehub/services/infrastructure/internal/app/constants/domain"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	coredatabase "grovehub/libs/core/database"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
	"grovehub/services/infrastructure/internal/app/entity"
	mapper "grovehub/services/infrastructure/internal/app/mappers/messaging"
	repository "grovehub/services/infrastructure/internal/app/repository/messaging"
	repositoryconstants "grovehub/services/infrastructure/internal/app/repository/messaging/constants"
	ownership "grovehub/services/infrastructure/internal/app/repository/messaging/helpers"
	validator "grovehub/services/infrastructure/internal/app/validators/messaging"
)

type messagingRepository struct {
	db        *gorm.DB
	validator validator.Validator
	mapper    mapper.Mapper
}

var _ repository.Repository = (*messagingRepository)(nil)

func New(db *gorm.DB, eventValidator validator.Validator, eventMapper mapper.Mapper) repository.Repository {
	return &messagingRepository{db: db, validator: eventValidator, mapper: eventMapper}
}

// Enqueue participates in the caller's GORM transaction (same PostgreSQL DB).
func (store *messagingRepository) Enqueue(ctx context.Context, event dto.Event) error {
	if store.db == nil || store.validator == nil || store.mapper == nil {
		return errorcode.ErrInvalidStore
	}
	validated, err := coreannotation.Process(event, store.validator.EventRules())
	if err != nil {
		return err
	}
	event = validated
	event, err = ownership.BindExecution(ctx, event)
	if err != nil {
		return err
	}
	entry, err := store.mapper.ToEntity(event, time.Now().UTC())
	if err != nil {
		return err
	}
	return coredatabase.TransactionDB(ctx, store.db).Table(entry.TableName()).Create(&entry).Error
}

func (store *messagingRepository) Claim(ctx context.Context, limit int, lease time.Duration) ([]entity.Messaging, error) {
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
		if err := tx.Table(table).Clauses(clause.Locking{Strength: repositoryconstants.LockStrengthUpdate, Options: repositoryconstants.LockOptionSkipLocked}).
			Where(repositoryconstants.ClaimableEventsCondition, messagingconstants.MessagingPending, now, messagingconstants.MessagingSending, now).
			Order(repositoryconstants.ClaimEventsOrder).Limit(limit).Find(&entries).Error; err != nil {
			return err
		}
		for index := range entries {
			if err := withIdentity(tx.Table(table), entries[index]).
				Updates(map[string]any{repositoryconstants.StatusColumn: messagingconstants.MessagingSending, repositoryconstants.LeaseUntilColumn: until, repositoryconstants.AttemptsColumn: gorm.Expr(repositoryconstants.AttemptsIncrementExpression)}).Error; err != nil {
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
	return db.Where(repositoryconstants.IdentityCondition,
		entry.ScopeLevel, entry.ProjectID, entry.TenantID, entry.EventID)
}

// finish fences off stale workers after a lease is reclaimed.
func (store *messagingRepository) finish(ctx context.Context, entry entity.Messaging, updates map[string]any) error {
	if store.db == nil {
		return errorcode.ErrInvalidStore
	}
	result := withIdentity(store.db.WithContext(ctx).Table(entity.Messaging{}.TableName()), entry).
		Where(repositoryconstants.LeaseOwnershipCondition, messagingconstants.MessagingSending, entry.Attempts, time.Now().UTC()).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New(repositoryconstants.LeaseLostMessage)
	}
	return nil
}

func (store *messagingRepository) MarkSent(ctx context.Context, entry entity.Messaging) error {
	return store.finish(ctx, entry, map[string]any{repositoryconstants.StatusColumn: messagingconstants.MessagingSent, repositoryconstants.LeaseUntilColumn: nil, repositoryconstants.PublishedAtColumn: time.Now().UTC()})
}

func (store *messagingRepository) MarkRetry(ctx context.Context, entry entity.Messaging) error {
	seconds := repositoryconstants.MinimumRetryDelay
	for index := 1; index < entry.Attempts && seconds < repositoryconstants.MaximumRetryDelay; index++ {
		seconds *= repositoryconstants.RetryBackoffMultiplier
	}
	next := time.Now().UTC().Add(time.Duration(seconds) * repositoryconstants.SecondsPerRetryUnit)
	return store.finish(ctx, entry, map[string]any{repositoryconstants.StatusColumn: messagingconstants.MessagingPending, repositoryconstants.LeaseUntilColumn: nil, repositoryconstants.NextAttemptAtColumn: next})
}

// PruneSent deletes only successfully published records older than the
// configured retention time, in bounded batches to avoid long table locks.
func (store *messagingRepository) PruneSent(ctx context.Context, olderThan time.Time, limit int) (int64, error) {
	if store.db == nil {
		return 0, errorcode.ErrInvalidStore
	}
	if limit <= 0 {
		return 0, nil
	}
	table := entity.Messaging{}.TableName()
	ids := store.db.WithContext(ctx).Table(table).Select(repositoryconstants.SentEventProjection).
		Where(repositoryconstants.SentEventAgeCondition, messagingconstants.MessagingSent, olderThan).
		Order(repositoryconstants.SentEventOrder).Limit(limit)
	result := store.db.WithContext(ctx).Table(table).Where(repositoryconstants.DeleteSentIdentityCondition, ids).
		Where(repositoryconstants.SentEventAgeCondition, messagingconstants.MessagingSent, olderThan).
		Delete(&entity.Messaging{})
	return result.RowsAffected, result.Error
}
