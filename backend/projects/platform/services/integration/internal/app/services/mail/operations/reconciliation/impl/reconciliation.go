package impl

import (
	"context"
	"errors"
	coreannotation "grovehub/libs/core/annotation"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"time"

	"grovehub/services/integration/client/mail"
	"grovehub/services/integration/internal/app/services/mail/operations/reconciliation"
	mailvalidator "grovehub/services/integration/internal/app/validators/mailreconciliation"
	mailvalidatorimpl "grovehub/services/integration/internal/app/validators/mailreconciliation/impl"
)

type operation struct {
	validator mailvalidator.Validator
	receipts  reconciliation.ReceiptReader
	snapshot  reconciliation.Snapshot
}

func New(receipts reconciliation.ReceiptReader, snapshot reconciliation.Snapshot) reconciliation.Operation {
	return &operation{validator: mailvalidatorimpl.NewMailReconciliationValidator(), receipts: receipts, snapshot: snapshot}
}

func (o *operation) Search(ctx context.Context, in mail.SearchRequest) (mail.Report, error) {
	validated, err := coreannotation.Process(in, o.validator.SearchRules())
	if err != nil {
		return mail.Report{}, err
	}
	in = validated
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
