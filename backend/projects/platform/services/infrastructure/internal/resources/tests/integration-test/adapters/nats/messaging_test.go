package nats_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"grovehub/services/infrastructure/client/messaging"
	adapters "grovehub/services/infrastructure/internal/app/adapters/messaging/nats"
	config "grovehub/services/infrastructure/internal/app/config/messaging"
)

func TestJetStreamPublishConsumeRetryDedupDurabilityAndCancellation(t *testing.T) {
	url := strings.TrimSpace(os.Getenv("NATS_TEST_URL"))
	if url == "" {
		t.Skip("requires an isolated authenticated NATS JetStream broker via NATS_TEST_URL")
	}
	prefix := fmt.Sprintf("codex-%d", time.Now().UnixNano())
	newAdapter := func() *adapters.Adapter {
		t.Helper()
		value, err := adapters.New(context.Background(), config.Messaging{
			Provider: config.ProviderNATS, NATSURL: url,
			QueueGroupPrefix: prefix, DurablePrefix: prefix,
			CloseTimeout: 2 * time.Second, AckWaitTimeout: 2 * time.Second,
			SubscribeTimeout: 5 * time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	topic := strings.ReplaceAll(prefix, "-", "_") + "_events"
	metadata := func(scope, project, tenant, id string) map[string]string {
		return map[string]string{"scope-level": scope, "project-id": project, "tenant-id": tenant, "event-id": id, "event-type": "test.v1"}
	}
	first := newAdapter()
	defer first.Close()
	ready := make(chan bool, 4)
	consumeCtx, stopConsume := context.WithCancel(messaging.WithConsumerGroup(ctx, "worker"))
	consumeCtx = messaging.WithSubscriptionObserver(consumeCtx, func(active bool) { ready <- active })
	var attempts atomic.Int32
	seen := make(chan messaging.Message, 8)
	done := make(chan error, 1)
	go func() {
		done <- first.Consume(consumeCtx, topic, func(_ context.Context, message messaging.Message) error {
			if string(message.Payload) == "retry" && attempts.Add(1) == 1 {
				return fmt.Errorf("retry once")
			}
			seen <- message
			return nil
		})
	}()
	waitReady(t, ctx, ready, true, done)
	if err := first.Publish(ctx, topic, []byte("retry"), metadata("TENANT", "project-a", "tenant-a", "retry-event")); err != nil {
		t.Fatal(err)
	}
	message := receive(t, ctx, seen)
	if string(message.Payload) != "retry" || message.Metadata["event-id"] != "retry-event" || attempts.Load() < 2 {
		t.Fatalf("failed delivery was not retried with metadata intact: %+v attempts=%d", message, attempts.Load())
	}
	for _, value := range []struct{ scope, project, tenant, id string }{
		{"TENANT", "project-a", "tenant-a", "same"},
		{"TENANT", "project-a", "tenant-b", "same"},
		{"PROJECT", "project-b", "", "same"},
	} {
		if err := first.Publish(ctx, topic, []byte(value.tenant+value.project), metadata(value.scope, value.project, value.tenant, value.id)); err != nil {
			t.Fatal(err)
		}
	}
	for range 3 {
		receive(t, ctx, seen)
	}
	// The identical scoped identity is deduplicated by JetStream while an
	// otherwise identical ID in another tenant or project remains distinct.
	if err := first.Publish(ctx, topic, []byte("duplicate"), metadata("TENANT", "project-a", "tenant-a", "same")); err != nil {
		t.Fatal(err)
	}
	debugConnection, err := nats.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer debugConnection.Close()
	debugJS, err := debugConnection.JetStream()
	if err != nil {
		t.Fatal(err)
	}
	ackInfo, err := debugJS.ConsumerInfo(topic, prefix+"-worker")
	if err != nil || ackInfo.NumAckPending != 0 || ackInfo.AckFloor.Stream != 4 {
		t.Fatalf("successful handlers were not acknowledged before shutdown: info=%+v err=%v", ackInfo, err)
	}
	streamInfo, err := debugJS.StreamInfo(topic)
	if err != nil || streamInfo.State.Msgs != 4 {
		t.Fatalf("same-scope event identity was not deduplicated while cross-scope identities remained distinct: info=%+v err=%v", streamInfo, err)
	}
	stopConsume()
	waitReady(t, ctx, ready, false, done)
	if err := <-done; err == nil {
		t.Fatal("canceled subscription should return its context error")
	}

	// A stable durable group resumes after reconnect and receives events
	// published while that group is offline.
	durableTopic := topic + "_durable"
	durableReady := make(chan bool, 2)
	durableCtx, stopDurable := context.WithCancel(messaging.WithConsumerGroup(ctx, "resume"))
	durableCtx = messaging.WithSubscriptionObserver(durableCtx, func(active bool) { durableReady <- active })
	durableDone := make(chan error, 1)
	durableMessages := make(chan messaging.Message, 2)
	go func() {
		durableDone <- first.Consume(durableCtx, durableTopic, func(_ context.Context, message messaging.Message) error {
			durableMessages <- message
			return nil
		})
	}()
	waitReady(t, ctx, durableReady, true, durableDone)
	if err := first.Publish(ctx, durableTopic, []byte("before"), metadata("PLATFORM", "", "", "before-event")); err != nil {
		t.Fatal(err)
	}
	if got := receive(t, ctx, durableMessages); string(got.Payload) != "before" {
		t.Fatalf("durable setup received unexpected event: %q", got.Payload)
	}
	waitAcked(t, ctx, debugJS, durableTopic, prefix+"-resume")
	stopDurable()
	waitReady(t, ctx, durableReady, false, durableDone)
	if err := <-durableDone; err == nil {
		t.Fatal("durable setup subscription should return its context error")
	}
	closedInfo, closedErr := debugJS.ConsumerInfo(durableTopic, prefix+"-resume")
	if closedErr != nil || closedInfo.AckFloor.Stream != 1 || closedInfo.NumAckPending != 0 {
		t.Fatalf("durable consumer did not retain its acknowledged offset after shutdown: info=%+v err=%v", closedInfo, closedErr)
	}
	if err := first.Publish(ctx, durableTopic, []byte("offline"), metadata("PLATFORM", "", "", "offline-event")); err != nil {
		t.Fatal(err)
	}
	second := newAdapter()
	defer second.Close()
	reopenReady := make(chan bool, 2)
	reopenCtx, stopReopen := context.WithCancel(messaging.WithConsumerGroup(ctx, "resume"))
	reopenCtx = messaging.WithSubscriptionObserver(reopenCtx, func(active bool) { reopenReady <- active })
	reopenDone := make(chan error, 1)
	go func() {
		reopenDone <- second.Consume(reopenCtx, durableTopic, func(_ context.Context, message messaging.Message) error {
			durableMessages <- message
			return nil
		})
	}()
	waitReady(t, ctx, reopenReady, true, reopenDone)
	if got := receive(t, ctx, durableMessages); string(got.Payload) != "offline" {
		t.Fatalf("durable group did not resume expected event: %q", got.Payload)
	}
	stopReopen()
	waitReady(t, ctx, reopenReady, false, reopenDone)
	if err := <-reopenDone; err == nil {
		t.Fatal("reopened subscription should return its context error")
	}
}

func waitAcked(t *testing.T, ctx context.Context, js nats.JetStreamContext, stream, consumer string) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		info, err := js.ConsumerInfo(stream, consumer)
		if err == nil && info.NumAckPending == 0 && info.AckFloor.Stream > 0 {
			return
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			t.Fatalf("timed out waiting for JetStream acknowledgment: info=%+v err=%v", info, err)
		}
	}
}

func waitReady(t *testing.T, ctx context.Context, ready <-chan bool, want bool, finished ...<-chan error) {
	t.Helper()
	for {
		select {
		case active := <-ready:
			if active == want {
				return
			}
		case err := <-finished[0]:
			t.Fatalf("subscription ended before state %v: %v", want, err)
		case <-ctx.Done():
			t.Fatalf("timed out waiting for subscription state %v: %v", want, ctx.Err())
		}
	}
}

func receive(t *testing.T, ctx context.Context, messages <-chan messaging.Message) messaging.Message {
	t.Helper()
	select {
	case message := <-messages:
		return message
	case <-ctx.Done():
		t.Fatal("timed out waiting for broker delivery")
		return messaging.Message{}
	}
}
