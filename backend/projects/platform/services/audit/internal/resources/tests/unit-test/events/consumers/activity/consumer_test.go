package activity_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	coreevents "grovehub/libs/core/events"
	coresearch "grovehub/libs/core/search"
	constants "grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
	consumercontract "grovehub/services/audit/internal/app/events/consumers/activity"
	activityimpl "grovehub/services/audit/internal/app/events/consumers/activity/impl"
	processimpl "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/impl"
	processstrategy "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/strategies/impl"
	activitymapper "grovehub/services/audit/internal/app/mappers/activity/impl"
	repo "grovehub/services/audit/internal/app/repository/activity"
	eventvalidator "grovehub/services/audit/internal/app/validators/events/impl"
	"grovehub/services/infrastructure/client/messaging"
)

type unit struct{}

func (unit) Run(ctx context.Context, operation func(context.Context) error) error {
	return operation(ctx)
}

type receipts struct{ err error }

func (r receipts) Create(context.Context, entity.EventReceipt) error { return r.err }
func (receipts) Check() error                                        { return nil }

type activities struct {
	calls int
	err   error
}

func (a *activities) Insert(context.Context, entity.Activity) error {
	a.calls++
	return a.err
}

func (*activities) Search(context.Context, string, string, string, coresearch.Query[string]) (coresearch.QueryResult[entity.Activity], error) {
	return coresearch.QueryResult[entity.Activity]{}, nil
}

type rejected struct {
	calls  int
	reason string
	err    error
}

func (r *rejected) Record(_ context.Context, _ string, _ []byte, reason string) error {
	r.calls++
	r.reason = reason
	return r.err
}

func TestConsumerDeliveryOutcomes(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	const account = "22222222-2222-4222-8222-222222222222"
	const id = "33333333-3333-4333-8333-333333333333"
	kind := coreevents.AuditActivityEventType
	now := time.Now().UTC()
	raw, err := json.Marshal(coreevents.Envelope[coreevents.AuditActivity]{
		ProjectID: project, EventID: id, EventType: kind, Version: 1,
		AggregateID: account, OccurredAt: now,
		Data: coreevents.AuditActivity{
			OccurrenceID: id, TenantID: "tenant", Source: "identity", AssetType: "ACCOUNT",
			AssetID: account, Operation: "UPDATED", OccurredAt: now,
			Data: json.RawMessage(`{"new":{"accountId":"22222222-2222-4222-8222-222222222222","version":1}}`),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	failure := errors.New("storage unavailable")
	for _, tc := range []struct {
		name, outcome, reason string
		change                func(*messaging.Message)
		insertErr             error
		rejectErr             error
		wantErr               error
		inserts               int
	}{
		{"accepted", constants.Accepted, "", nil, nil, nil, nil, 1},
		{"malformed", constants.InvalidEvent, constants.InvalidEventReason, func(m *messaging.Message) { m.Payload = []byte("invalid") }, nil, nil, nil, 0},
		{"foreign delivery", constants.InvalidEvent, constants.InvalidEventReason, func(m *messaging.Message) { m.Metadata["project-id"] = account }, nil, nil, nil, 0},
		{"wrong type", constants.InvalidEvent, constants.InvalidEventReason, func(m *messaging.Message) { m.Metadata["event-type"] = "identity.role.changed.v1" }, nil, nil, nil, 0},
		{"identity conflict", constants.IdentityConflict, constants.IdentityConflictReason, nil, repo.ErrConflict, nil, nil, 1},
		{"insert failure", constants.Retry, "", nil, failure, nil, failure, 1},
		{"quarantine failure", constants.IdentityConflict, constants.IdentityConflictReason, nil, repo.ErrConflict, failure, failure, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := messaging.Message{Payload: raw, Metadata: map[string]string{
				"scope-level": "TENANT", "project-id": project, "tenant-id": "tenant", "event-id": id, "event-type": kind, "source": "identity", "producer-source": "identity",
			}}
			if tc.change != nil {
				tc.change(&m)
			}
			a := &activities{err: tc.insertErr}
			r := &rejected{err: tc.rejectErr}
			outcome, err := newConsumer(a, receipts{}, r).Process(context.Background(), kind, m)
			if outcome != tc.outcome || !errors.Is(err, tc.wantErr) || a.calls != tc.inserts || r.reason != tc.reason {
				t.Fatalf("unexpected outcome=%s error=%v inserts=%d rejection=%s", outcome, err, a.calls, r.reason)
			}
			if (tc.reason != "") != (r.calls == 1) {
				t.Fatal("incorrect quarantine calls")
			}
		})
	}
	a := &activities{}
	if _, err := newConsumer(a, receipts{}, nil).Process(context.Background(), kind, messaging.Message{}); err == nil || a.calls != 0 {
		t.Fatal("invalid event without quarantine was acknowledged")
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	outcome, err := newConsumer(a, receipts{}, &rejected{}).Process(cancelled, kind, messaging.Message{Payload: raw})
	if outcome != constants.Retry || !errors.Is(err, context.Canceled) || a.calls != 0 {
		t.Fatal("cancelled processing did not retry")
	}
}

func newConsumer(a repo.Repository, receiptRepo receipts, rejectedRepo *rejected) consumercontract.Consumer {
	strategy := processstrategy.New(unit{}, a, receiptRepo, rejectedRepo, eventvalidator.New(), activitymapper.NewActivityMapper())
	return activityimpl.New(processimpl.New(strategy))
}
