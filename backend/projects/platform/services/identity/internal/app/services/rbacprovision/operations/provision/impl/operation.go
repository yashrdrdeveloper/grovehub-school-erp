package impl

import (
	"context"

	coredb "grovehub/libs/core/database"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/services/rbacprovision"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/provision"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/flows"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/helpers"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/strategies"
)

type operation struct {
	uow      coredb.UnitOfWork
	strategy strategies.ProvisionStrategy
}

var _ provision.Operation = (*operation)(nil)

func New(uow coredb.UnitOfWork, strategy strategies.ProvisionStrategy) provision.Operation {
	return &operation{uow: uow, strategy: strategy}
}

// @ChainOfResponsibility
func (o *operation) Apply(ctx context.Context, manifest rbacprovision.Manifest, operator, digest string) (rbacprovision.Result, error) {
	if err := helpers.Validate(manifest, operator, digest); err != nil {
		return rbacprovision.Result{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(o) || utils.IsNull(o.uow) {
		return rbacprovision.Result{}, coredb.ErrMissingDatabase
	}
	if utils.IsNull(o.strategy) {
		return rbacprovision.Result{}, rbacprovision.ErrInvalid
	}
	if err := o.strategy.ValidateDependencies(); err != nil {
		return rbacprovision.Result{}, err
	}
	if coredb.TransactionActive(ctx) {
		return rbacprovision.Result{}, rbacprovision.ErrConflict
	}
	state := &flows.Provision{Manifest: manifest, Operator: operator, Digest: digest}
	var result rbacprovision.Result
	err := o.uow.Run(ctx, func(tx context.Context) error {
		value, _, err := corepipeline.RunService(tx, state,
			o.strategy.Lock,
			o.strategy.RequireUnprovisioned,
			o.strategy.RegisterCatalog,
			o.strategy.ResolvePermissions,
			o.strategy.CreateRole,
			o.strategy.AssignAdministrators,
			o.strategy.VerifyAdministrators,
			o.strategy.WriteReceipt,
		)
		result = value
		return err
	})
	if err != nil {
		return rbacprovision.Result{}, err
	}
	return result, nil
}
