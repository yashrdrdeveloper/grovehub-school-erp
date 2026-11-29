package messaging

import (
    "errors"
    "net"
    "net/url"
    "os"
    "strings"
    "time"
)

const ProviderNATS = "nats"

type Messaging struct {
    Provider string
    NATSURL string
    QueueGroupPrefix string
    DurablePrefix string
    CloseTimeout time.Duration
    AckWaitTimeout time.Duration
    SubscribeTimeout time.Duration
}

// FromEnv loads runtime transport configuration without any fixed broker
// address or durable/group names embedded in Go application defaults.
func FromEnv() Messaging {
    provider := strings.TrimSpace(os.Getenv("GROVEHUB_MESSAGING_PROVIDER"))
    if provider == "" { provider = ProviderNATS }
    return Messaging{
        Provider: provider,
        NATSURL: strings.TrimSpace(os.Getenv("GROVEHUB_NATS_URL")),
        QueueGroupPrefix: strings.TrimSpace(os.Getenv("GROVEHUB_NATS_QUEUE_GROUP_PREFIX")),
        DurablePrefix: strings.TrimSpace(os.Getenv("GROVEHUB_NATS_DURABLE_PREFIX")),
        CloseTimeout: 30*time.Second,
        AckWaitTimeout: 30*time.Second,
        SubscribeTimeout: 30*time.Second,
    }
}

func (config Messaging) Validate() error {
    if strings.TrimSpace(config.Provider)=="" { return errors.New("GROVEHUB_MESSAGING_PROVIDER is required") }
    if config.Provider != ProviderNATS { return nil } // Registry validates supported providers.
    if config.NATSURL=="" { return errors.New("GROVEHUB_NATS_URL is required") }
    if err := validateBrokerURL(config.NATSURL); err != nil {
        return err
    }
    if config.QueueGroupPrefix=="" { return errors.New("GROVEHUB_NATS_QUEUE_GROUP_PREFIX is required") }
    if config.DurablePrefix=="" { return errors.New("GROVEHUB_NATS_DURABLE_PREFIX is required") }
    return nil
}

// The Infrastructure service is the only broker client. Anonymous endpoints
// are never valid, and credentials may use plaintext only on loopback.
func validateBrokerURL(raw string) error {
    parsed, err := url.Parse(raw)
    if err != nil || parsed.Hostname() == "" ||
        (parsed.Scheme != "nats" && parsed.Scheme != "tls") ||
        parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" ||
        parsed.ForceQuery {
        return errors.New("invalid GROVEHUB_NATS_URL: expected a single NATS or TLS broker URL")
    }
    if parsed.User == nil || parsed.User.Username() == "" {
        return errors.New("GROVEHUB_NATS_URL requires broker credentials")
    }
    password, present := parsed.User.Password()
    if !present || password == "" {
        return errors.New("GROVEHUB_NATS_URL requires a broker password")
    }
    host := parsed.Hostname()
    ip := net.ParseIP(host)
    if parsed.Scheme != "tls" && !strings.EqualFold(host, "localhost") &&
        (ip == nil || !ip.IsLoopback()) {
        return errors.New("GROVEHUB_NATS_URL requires TLS for non-loopback brokers")
    }
    return nil
}

func DefaultMessaging() Messaging { return FromEnv() }
