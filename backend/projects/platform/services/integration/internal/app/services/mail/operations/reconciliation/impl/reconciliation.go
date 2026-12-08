package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"strings"
	"time"

	"github.com/google/uuid"
	"grovehub/services/integration/client/mail"
	communicationconstants "grovehub/services/integration/internal/app/constants/communication"
	"grovehub/services/integration/internal/app/services/mail/operations/reconciliation"
)

type operation struct {
	receipts reconciliation.ReceiptReader
	snapshot reconciliation.Snapshot
}

func New(receipts reconciliation.ReceiptReader, snapshot reconciliation.Snapshot) reconciliation.Operation {
	return &operation{receipts: receipts, snapshot: snapshot}
}

func (o *operation) Search(ctx context.Context, in mail.SearchRequest) (mail.Report, error) {
	if in.TenantID == "" || strings.TrimSpace(in.TenantID) != in.TenantID || in.Limit < communicationconstants.MinimumReceiptPageSize || in.Limit > communicationconstants.MaximumReceiptPageSize {
		return mail.Report{}, mail.ErrInvalidScope
	}
	if in.After == "" {
		in.After = uuid.Nil.String()
	}
	id, err := uuid.Parse(in.After)
	if err != nil || id.String() != in.After {
		return mail.Report{}, mail.ErrInvalidScope
	}
	if o.receipts == nil || o.snapshot == nil {
		return mail.Report{}, errors.New(errorconstants.ReconciliationUnavailableMessage)
	}
	report := mail.Report{TenantID: in.TenantID, Receipts: make([]mail.Receipt, 0, in.Limit+1)}
	err = o.snapshot(ctx, func(ctx context.Context, _ time.Time) error {
		after := in.After
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			receipts, err := o.receipts.ListReceiptPage(ctx, in.TenantID, after, reconciliation.BatchSize)
			if err != nil {
				return err
			}
			for _, receipt := range receipts {
				if receipt.DeliveryID <= after {
					return errors.New(errorconstants.InvalidReconciliationPageOrderMessage)
				}
				after = receipt.DeliveryID
				report.Receipts = append(report.Receipts, mail.Receipt{
					DeliveryID: receipt.DeliveryID, State: receipt.State,
					ReservedAt: receipt.ReservedAt, AcceptedAt: receipt.AcceptedAt,
				})
				if len(report.Receipts) > in.Limit {
					return nil
				}
			}
			if len(receipts) < reconciliation.BatchSize {
				return nil
			}
		}
	})
	if err != nil {
		return mail.Report{}, err
	}
	if len(report.Receipts) > in.Limit {
		report.Receipts = report.Receipts[:in.Limit]
		report.NextCursor = report.Receipts[in.Limit-1].DeliveryID
	}
	return report, nil
}
