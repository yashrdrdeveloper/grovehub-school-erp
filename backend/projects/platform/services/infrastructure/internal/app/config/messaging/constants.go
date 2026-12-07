package messaging

import "time"

const (
	ProviderEnvironmentKey          = "GROVEHUB_MESSAGING_PROVIDER"
	NATSURLEnvironmentKey           = "GROVEHUB_NATS_URL"
	NATSQueueGroupPrefixEnvKey      = "GROVEHUB_NATS_QUEUE_GROUP_PREFIX"
	NATSDurablePrefixEnvironmentKey = "GROVEHUB_NATS_DURABLE_PREFIX"

	DefaultProvider  = "nats"
	NATSScheme       = "nats"
	TLSScheme        = "tls"
	LoopbackHostname = "localhost"

	RequiredProviderMessage         = "GROVEHUB_MESSAGING_PROVIDER is required"
	RequiredNATSURLMessage          = "GROVEHUB_NATS_URL is required"
	InvalidNATSURLMessage           = "invalid GROVEHUB_NATS_URL: expected a single NATS or TLS broker URL"
	NATSCredentialsMessage          = "GROVEHUB_NATS_URL requires broker credentials"
	NATSPasswordMessage             = "GROVEHUB_NATS_URL requires a broker password"
	NATSTLSMessage                  = "GROVEHUB_NATS_URL requires TLS for non-loopback brokers"
	RequiredQueueGroupPrefixMessage = "GROVEHUB_NATS_QUEUE_GROUP_PREFIX is required"
	RequiredDurablePrefixMessage    = "GROVEHUB_NATS_DURABLE_PREFIX is required"

	DefaultCloseTimeout     = 30 * time.Second
	DefaultAckWaitTimeout   = 30 * time.Second
	DefaultSubscribeTimeout = 30 * time.Second
)
