package messaging_test

import (
    "strings"
    "testing"
    "grovehub/services/infrastructure/internal/app/config/messaging"
)

func TestFromEnvUsesConfiguredBroker(t *testing.T) {
    t.Setenv("GROVEHUB_MESSAGING_PROVIDER", "nats")
    t.Setenv("GROVEHUB_NATS_URL", "tls://infrastructure:test-password@broker.internal:5222")
    t.Setenv("GROVEHUB_NATS_QUEUE_GROUP_PREFIX", "school-workers")
    t.Setenv("GROVEHUB_NATS_DURABLE_PREFIX", "school-durable")
    config:=messaging.FromEnv()
    if config.NATSURL!="tls://infrastructure:test-password@broker.internal:5222" || config.QueueGroupPrefix!="school-workers" || config.DurablePrefix!="school-durable" {t.Fatalf("invalid env configuration: %+v",config)}
    if err:=config.Validate();err!=nil {t.Fatal(err)}
}

func TestFromEnvRequiresBrokerSettings(t *testing.T) {
    t.Setenv("GROVEHUB_MESSAGING_PROVIDER", "nats")
    t.Setenv("GROVEHUB_NATS_URL","")
    t.Setenv("GROVEHUB_NATS_QUEUE_GROUP_PREFIX","school")
    t.Setenv("GROVEHUB_NATS_DURABLE_PREFIX","school")
    if err:=messaging.FromEnv().Validate();err==nil||!strings.Contains(err.Error(),"GROVEHUB_NATS_URL"){t.Fatalf("missing broker URL should fail: %v",err)}
}

func TestBrokerAuthenticationAndTransport(t *testing.T) {
    for _, tc := range []struct {
        url string
        valid bool
    }{
        {"nats://localhost:4222", false},
        {"nats://infrastructure@localhost:4222", false},
        {"nats://infrastructure:@localhost:4222", false},
        {"nats://:password@localhost:4222", false},
        {"nats://infrastructure:password@localhost:4222", true},
        {"nats://infrastructure:password@127.0.0.1:4222", true},
        {"nats://infrastructure:password@[::1]:4222", true},
        {"nats://infrastructure:password@broker.internal:4222", false},
        {"tls://infrastructure:password@broker.internal:4222", true},
        {"https://infrastructure:password@broker.internal:4222", false},
        {"tls://infrastructure:password@broker.internal:4222/path", false},
        {"tls://infrastructure:password@broker.internal:4222?x=y", false},
        {"tls://infrastructure:password@broker.internal:4222#fragment", false},
    } {
        config := messaging.Messaging{Provider: messaging.ProviderNATS, NATSURL: tc.url,
            QueueGroupPrefix: "platform", DurablePrefix: "platform"}
        err := config.Validate()
        if (err == nil) != tc.valid {
            t.Fatalf("unexpected validation result for %q: %v", tc.url, err)
        }
        if err != nil && strings.Contains(err.Error(), "password@") {
            t.Fatal("credential leaked in error")
        }
    }
}
