package impl

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
	"grovehub/services/identity/internal/app/repository/approvalpolicy/constants"
	"grovehub/services/identity/internal/app/repository/approvalpolicy/helpers"
	"grovehub/services/identity/internal/app/repository/authority"
	authorityconstants "grovehub/services/identity/internal/app/repository/authority/constants"
	"grovehub/services/identity/internal/app/repository/rbacprovision"
)

type Provisioner struct {
	db             *gorm.DB
	readiness      rbacprovision.Readiness
	administrators authority.AdministratorReader
}

var _ approvalpolicy.Provisioner = (*Provisioner)(nil)

func New(db *gorm.DB, readiness rbacprovision.Readiness, administrators authority.AdministratorReader) approvalpolicy.Provisioner {
	return &Provisioner{db: db, readiness: readiness, administrators: administrators}
}

func (writer *Provisioner) Apply(ctx context.Context, manifest approvalpolicy.Manifest, operatorID string, digest string) (approvalpolicy.Receipt, error) {
	if err := helpers.Validate(manifest, operatorID, digest); err != nil {
		return approvalpolicy.Receipt{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(writer) || utils.IsNull(writer.db) || utils.IsNull(writer.readiness) || utils.IsNull(writer.administrators) {
		return approvalpolicy.Receipt{}, coredatabase.ErrMissingDatabase
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return approvalpolicy.Receipt{}, err
	}
	receipt := approvalpolicy.Receipt{ReceiptID: id.String(), Policies: make([]approvalpolicy.Activated, 0, len(manifest.Policies))}
	err = coredatabase.RunTransaction(ctx, writer.db, func(tx context.Context) error {
		db := coredatabase.TransactionDB(tx, writer.db)
		// Offline only; caller must not already hold tenant authority locks.
		if err := db.Exec(authorityconstants.LockGlobalExclusive).Error; err != nil {
			return err
		}
		if err := db.Exec(constants.Lock).Error; err != nil {
			return err
		}
		if err := writer.readiness.Require(tx, manifest.TenantID); err != nil {
			return err
		}
		count, err := writer.administrators.Count(tx, manifest.TenantID)
		if err != nil {
			return err
		}
		if count < 1 {
			return authority.ErrBootstrapRequired
		}
		if err := db.Raw(constants.Author, manifest.TenantID, manifest.AuthorID).Scan(&count).Error; err != nil {
			return err
		}
		if utils.IsNotEqual(count, 1) {
			return approvalpolicy.ErrInvalid
		}
		for _, revision := range manifest.Policies {
			activated, err := activate(db, manifest, revision)
			if err != nil {
				return err
			}
			receipt.Policies = append(receipt.Policies, activated)
		}
		payload, err := json.Marshal(receipt)
		if err != nil {
			return err
		}
		return db.Exec(constants.Receipt, receipt.ReceiptID, manifest.TenantID, operatorID, manifest.AuthorID, digest, string(payload)).Error
	})
	if err != nil {
		return approvalpolicy.Receipt{}, err
	}
	return receipt, nil
}
