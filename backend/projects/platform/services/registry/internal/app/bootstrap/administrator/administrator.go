package administrator

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"grovehub/libs/core/id"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	status "grovehub/services/registry/internal/app/constants/domain"

	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	validator "grovehub/services/registry/internal/app/validators/workload"
)

var ErrAlreadyInitialized = errors.New("registry workloads already initialized")

// Input contains public credential material only. The private key stays with
// the administrator workload and never enters the Registry database.
type Input struct {
	Issuer     string
	Subject    string
	KeyID      string
	PublicKey  string
	ValidFrom  time.Time
	ValidUntil time.Time
}

// Initialize is an offline, explicitly invoked database-owner operation.
// It is not a runtime authorization fallback or an HTTP endpoint.
func Initialize(ctx context.Context, db *gorm.DB, input Input) (string, error) {
	if ctx == nil || ctx.Err() != nil || db == nil {
		return "", errors.New("registry database and live context required")
	}

	now := time.Now().UTC()
	if err := validator.ValidateCreate(dto.CreateInput{
		Issuer:  input.Issuer,
		Subject: input.Subject,
	}); err != nil {
		return "", err
	}

	publicKey, err := validator.ValidateKey(dto.KeyInput{
		KeyID:      input.KeyID,
		PublicKey:  input.PublicKey,
		ValidFrom:  input.ValidFrom,
		ValidUntil: input.ValidUntil,
	}, now)
	if err != nil {
		return "", err
	}
	if input.ValidFrom.After(now) {
		return "", errors.New("administrator key must already be valid")
	}

	workloadID, err := id.NewUUIDv7()
	if err != nil {
		return "", err
	}

	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialize initialization with other initializers and workload writes.
		if err := tx.Exec("LOCK TABLE registry.workloads IN SHARE ROW EXCLUSIVE MODE").Error; err != nil {
			return err
		}

		var count int64
		if err := tx.Table("registry.workloads").Count(&count).Error; err != nil {
			return err
		}
		if count != 0 {
			return ErrAlreadyInitialized
		}

		createdAt := time.Now().UTC()
		if !input.ValidUntil.After(createdAt) {
			return errors.New("administrator key expired during initialization")
		}

		workload := entity.Workload{
			WorkloadID: workloadID,
			Issuer:     input.Issuer,
			Subject:    input.Subject,
			Status:     status.Active,
			Version:    status.InitialVersion,
			CreatedAt:  createdAt,
			UpdatedAt:  createdAt,
		}
		if err := tx.Table("registry.workloads").Create(&workload).Error; err != nil {
			return err
		}

		key := entity.WorkloadKey{
			KeyID:      input.KeyID,
			WorkloadID: workloadID,
			PublicKey:  publicKey,
			ValidFrom:  input.ValidFrom.UTC(),
			ValidUntil: input.ValidUntil.UTC(),
			CreatedAt:  createdAt,
		}
		if err := tx.Table("registry.workload_keys").Create(&key).Error; err != nil {
			return err
		}

		// Only platform operations are seeded. Project and tenant grants
		// must be issued explicitly for their concrete target identifiers.
		for _, name := range platformCapabilities() {
			grantID, err := id.NewUUIDv7()
			if err != nil {
				return err
			}

			grant := entity.WorkloadGrant{
				GrantID:    grantID,
				WorkloadID: workloadID,
				Scope:      scope.Platform,
				Capability: name,
				CreatedAt:  createdAt,
			}
			if err := tx.Table("registry.workload_grants").Create(&grant).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	return workloadID, nil
}

func platformCapabilities() []string {
	return []string{
		capability.ProjectCreate,
		capability.WorkloadRead,
		capability.WorkloadCreate,
		capability.WorkloadStatus,
		capability.KeyRegister,
		capability.KeyRevoke,
		capability.GrantCreate,
		capability.GrantRevoke,
		capability.CapabilityRegister,
	}
}
