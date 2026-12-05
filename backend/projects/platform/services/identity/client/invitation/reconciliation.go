package invitation

import (
	"context"

	"grovehub/services/integration/client/mail"
)

type mailJobReader struct{ reader DeliveryReader }

// TODO(communication-service): remove this adapter when Identity consumes the
// Communication service client; it exists only for the current reconciliation flow.
func AsMailJobReader(reader DeliveryReader) mail.JobReader {
	if reader == nil {
		return nil
	}
	return &mailJobReader{reader: reader}
}

func (r *mailJobReader) ListDeliveryPage(ctx context.Context, tenantID, after string, limit int) ([]mail.Delivery, error) {
	rows, err := r.reader.ListDeliveryPage(ctx, tenantID, after, limit)
	if err != nil || rows == nil {
		return nil, err
	}
	result := make([]mail.Delivery, 0, len(rows))
	for _, row := range rows {
		result = append(result, mail.Delivery{
			DeliveryID: row.DeliveryID, AccountID: row.AccountID, Purpose: row.Purpose,
			SentAt: row.SentAt, SuppressedAt: row.SuppressedAt,
			SuppressionReason: row.SuppressionReason, LeaseUntil: row.LeaseUntil,
		})
	}
	return result, nil
}
