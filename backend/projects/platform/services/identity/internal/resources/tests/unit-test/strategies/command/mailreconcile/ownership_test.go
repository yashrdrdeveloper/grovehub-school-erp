package mailreconcile

import (
	"testing"
	"time"

	integrationaccessor "grovehub/services/identity/internal/app/accessor/integration"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation"
	"grovehub/services/identity/internal/app/strategies/command/mailreconcile"
)

func TestInvitationReconciliationClassification(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	stale := now.Add(-3 * time.Minute)
	uncertain := "DELIVERY_UNCERTAIN"
	for _, test := range []struct {
		name    string
		job     *invitationrepo.Delivery
		receipt *integrationaccessor.Receipt
		want    string
	}{
		{name: "uncertain", job: &invitationrepo.Delivery{SuppressionReason: &uncertain}, want: "REVIEW_UNCERTAIN"},
		{name: "sent without acceptance", job: &invitationrepo.Delivery{SentAt: &now}, receipt: &integrationaccessor.Receipt{State: "DISPATCHING"}, want: "SENT_WITHOUT_ACCEPTANCE"},
		{name: "stale dispatch", job: &invitationrepo.Delivery{}, receipt: &integrationaccessor.Receipt{State: "DISPATCHING", ReservedAt: &stale}, want: "STALE_DISPATCH"},
		{name: "active lease", job: &invitationrepo.Delivery{LeaseUntil: &now}, receipt: &integrationaccessor.Receipt{State: "DISPATCHING", ReservedAt: &stale}},
		{name: "accepted without sent", job: &invitationrepo.Delivery{}, receipt: &integrationaccessor.Receipt{State: "ACCEPTED"}, want: "ACCEPTED_WITHOUT_SENT"},
		{name: "suppressed", job: &invitationrepo.Delivery{SuppressedAt: &now}},
		{name: "receipt without invitation", receipt: &integrationaccessor.Receipt{State: "ACCEPTED"}, want: "RECEIPT_WITHOUT_JOB"},
		{name: "pending", job: &invitationrepo.Delivery{}},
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
	jobs := []invitationrepo.Delivery{{DeliveryID: "a"}, {DeliveryID: "c"}}
	receipts := []integrationaccessor.Receipt{{DeliveryID: "b"}, {DeliveryID: "c"}, {DeliveryID: "d"}}
	pairs := mailreconcile.Merge(jobs, receipts, 10)
	if len(pairs) != 4 || pairs[0].ID != "a" || pairs[1].ID != "b" || pairs[2].ID != "c" || pairs[2].Job == nil || pairs[2].Receipt == nil || pairs[3].ID != "d" {
		t.Fatalf("unexpected merge: %+v", pairs)
	}
}
