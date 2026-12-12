package impl

import (
	"context"
	"errors"
	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"time"

	"grovehub/services/integration/client/mail"
	"grovehub/services/integration/internal/app/services/mail/operations/reconciliation"
	mailvalidator "grovehub/services/integration/internal/app/validators/mailreconciliation"
)

type operation struct {
	validator mailvalidator.Validator
	receipts  reconciliation.ReceiptReader
	snapshot  reconciliation.Snapshot
}

func New(receipts reconciliation.ReceiptReader, snapshot reconciliation.Snapshot, validator mailvalidator.Validator) reconciliation.Operation {
	return &operation{validator: validator, receipts: receipts, snapshot: snapshot}
}

func (o *operation) Search(ctx context.Context, in mail.SearchRequest) (mail.Report, error) {
	if utils.IsNull(o) || utils.IsNull(o.validator) {
		return mail.Report{}, errors.New(errorconstants.ReconciliationUnavailableMessage)
	}
	validated, err := coreannotation.Process(in, o.validator.SearchRules())
	if err != nil {
		return mail.Report{}, err
	}
	in = validated
	if utils.IsNull(o.receipts) || utils.IsNull(o.snapshot) {
		return mail.Report{}, errors.New(errorconstants.ReconciliationUnavailableMessage)
	}
	if utils.IsNull(ctx) {
		return mail.Report{}, errors.New(errorconstants.ReconciliationUnavailableMessage)
	}
	if err := ctx.Err(); err != nil {
		return mail.Report{}, err
	}
	report := mail.Report{TenantID: in.TenantID, Receipts: make([]mail.Receipt, 0, in.Limit+1)}
	err = o.snapshot.Run(ctx, func(ctx context.Context, _ time.Time) error {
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
