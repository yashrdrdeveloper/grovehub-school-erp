package integration

import (
	"context"

	"grovehub/services/identity/client/invitation"
	mailclient "grovehub/services/integration/client/mail"
)

type mailJobReader struct{ reader invitation.DeliveryReader }

// MailJobReader adapts Identity's read-only invitation projection to the
// Integration operator client's generic reconciliation input.
func MailJobReader(reader invitation.DeliveryReader) mailclient.JobReader {
	if reader == nil {
		return nil
	}
	return mailJobReader{reader: reader}
}

func (r mailJobReader) ListDeliveryPage(ctx context.Context, tenantID, after string, limit int) ([]mailclient.Delivery, error) {
	rows, err := r.reader.ListDeliveryPage(ctx, tenantID, after, limit)
	if err != nil || rows == nil {
		return nil, err
	}
	result := make([]mailclient.Delivery, 0, len(rows))
	for _, row := range rows {
		result = append(result, mailclient.Delivery{
			DeliveryID: row.DeliveryID, AccountID: row.AccountID, Purpose: row.Purpose,
			SentAt: row.SentAt, SuppressedAt: row.SuppressedAt,
			SuppressionReason: row.SuppressionReason, LeaseUntil: row.LeaseUntil,
		})
	}
	return result, nil
}
