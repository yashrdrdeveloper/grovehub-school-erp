package mailreconcile

import (
	"testing"
	"time"

	"grovehub/services/identity/client/invitation"
	integrationaccessor "grovehub/services/identity/internal/app/accessor/integration"
	"grovehub/services/identity/internal/app/strategies/command/mailreconcile"
)

func TestInvitationReconciliationClassification(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	stale := now.Add(-3 * time.Minute)
	uncertain := "DELIVERY_UNCERTAIN"
	for _, test := range []struct {
		name    string
		job     *invitation.Delivery
		receipt *integrationaccessor.Receipt
		want    string
	}{
		{name: "uncertain", job: &invitation.Delivery{SuppressionReason: &uncertain}, want: "REVIEW_UNCERTAIN"},
		{name: "sent without acceptance", job: &invitation.Delivery{SentAt: &now}, receipt: &integrationaccessor.Receipt{State: "DISPATCHING"}, want: "SENT_WITHOUT_ACCEPTANCE"},
		{name: "stale dispatch", job: &invitation.Delivery{}, receipt: &integrationaccessor.Receipt{State: "DISPATCHING", ReservedAt: &stale}, want: "STALE_DISPATCH"},
		{name: "active lease", job: &invitation.Delivery{LeaseUntil: &now}, receipt: &integrationaccessor.Receipt{State: "DISPATCHING", ReservedAt: &stale}},
		{name: "accepted without sent", job: &invitation.Delivery{}, receipt: &integrationaccessor.Receipt{State: "ACCEPTED"}, want: "ACCEPTED_WITHOUT_SENT"},
		{name: "suppressed", job: &invitation.Delivery{SuppressedAt: &now}},
		{name: "receipt without invitation", receipt: &integrationaccessor.Receipt{State: "ACCEPTED"}, want: "RECEIPT_WITHOUT_JOB"},
		{name: "pending", job: &invitation.Delivery{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			row := mailreconcile.Classify(mailreconcile.DeliveryPair{ID: "00000000-0000-0000-0000-000000000001", Job: test.job, Receipt: test.receipt}, now)
			if row.Disposition != test.want {
				t.Fatalf("disposition=%q want=%q row=%+v", row.Disposition, test.want, row)
			}
		})
	}
}

func TestMergeDeliveryAndReceiptPages(t *testing.T) {
	jobs := []invitation.Delivery{{DeliveryID: "a"}, {DeliveryID: "c"}}
	receipts := []integrationaccessor.Receipt{{DeliveryID: "b"}, {DeliveryID: "c"}, {DeliveryID: "d"}}
	pairs := mailreconcile.Merge(jobs, receipts, 10)
	if len(pairs) != 4 || pairs[0].ID != "a" || pairs[1].ID != "b" || pairs[2].ID != "c" || pairs[2].Job == nil || pairs[2].Receipt == nil || pairs[3].ID != "d" {
		t.Fatalf("unexpected merge: %+v", pairs)
	}
}
