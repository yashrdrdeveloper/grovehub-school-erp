package impl

import (
	"context"
	"strings"

	"grovehub/libs/core/utils"
	receiptrepo "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt"
	"grovehub/services/identity/internal/app/services/rbacprovision"
)

type Readiness struct {
	receipts receiptrepo.Reader
}

var _ rbacprovision.Readiness = (*Readiness)(nil)

func NewReadiness(receipts receiptrepo.Reader) rbacprovision.Readiness {
	return &Readiness{receipts: receipts}
}

func (reader *Readiness) Require(ctx context.Context, tenantID string) error {
	if utils.IsNull(ctx) || utils.IsNull(reader) || utils.IsNull(reader.receipts) || utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) {
		return rbacprovision.ErrNotReady
	}
	ready, err := reader.receipts.ExistsByTenant(ctx, tenantID)
	if err != nil {
		return err
	}
	if !ready {
		return rbacprovision.ErrNotReady
	}
	return nil
}
