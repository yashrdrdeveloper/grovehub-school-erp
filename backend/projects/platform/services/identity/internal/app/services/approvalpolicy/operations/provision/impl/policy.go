package impl

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	policyrepo "grovehub/services/identity/internal/app/repository/approvalpolicy"
	policyreceiptrepo "grovehub/services/identity/internal/app/repository/approvalpolicyreceipt"
	policyreceiptimpl "grovehub/services/identity/internal/app/repository/approvalpolicyreceipt/impl"
	policysteprepo "grovehub/services/identity/internal/app/repository/approvalpolicystep"
	policystepimpl "grovehub/services/identity/internal/app/repository/approvalpolicystep/impl"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	provisioncontract "grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision"
	approvalpolicyqueries "grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/constants/query"
	"grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/helpers"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authorityqueries "grovehub/services/identity/internal/app/services/authorization/authority/constants/query"
	"grovehub/services/identity/internal/app/services/rbacprovision"
)

type Provisioner struct {
	db             *gorm.DB
	readiness      rbacprovision.Readiness
	administrators authority.AdministratorReader
	steps          policysteprepo.Repository
	receipts       policyreceiptrepo.Repository
	policies       policyrepo.Repository
}

var _ provisioncontract.Operation = (*Provisioner)(nil)

func New(db *gorm.DB, readiness rbacprovision.Readiness, administrators authority.AdministratorReader, policies policyrepo.Repository) provisioncontract.Operation {
	return &Provisioner{db: db, readiness: readiness, administrators: administrators, policies: policies, steps: policystepimpl.New(db), receipts: policyreceiptimpl.New(db)}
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
		if err := db.Exec(authorityqueries.LockGlobalExclusive).Error; err != nil {
			return err
		}
		if err := db.Exec(approvalpolicyqueries.Lock).Error; err != nil {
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
		if err := db.Raw(approvalpolicyqueries.Author, manifest.TenantID, manifest.AuthorID).Scan(&count).Error; err != nil {
			return err
		}
		if utils.IsNotEqual(count, 1) {
			return approvalpolicy.ErrInvalid
		}
		for _, revision := range manifest.Policies {
			activated, err := activate(tx, db, manifest, revision, writer.policies, writer.steps)
			if err != nil {
				return err
			}
			receipt.Policies = append(receipt.Policies, activated)
		}
		payload, err := json.Marshal(receipt)
		if err != nil {
			return err
		}
		return writer.receipts.Create(tx, entity.ApprovalPolicyReceipt{ReceiptID: receipt.ReceiptID, TenantID: manifest.TenantID, OperatorID: operatorID, AuthorID: manifest.AuthorID, InputSHA256: digest, Result: payload})
	})
	if err != nil {
		return approvalpolicy.Receipt{}, err
	}
	return receipt, nil
}
