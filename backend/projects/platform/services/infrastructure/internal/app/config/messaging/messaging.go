package messaging

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"time"
)

const ProviderNATS = DefaultProvider

type Messaging struct {
	Provider         string
	NATSURL          string
	QueueGroupPrefix string
	DurablePrefix    string
	CloseTimeout     time.Duration
	AckWaitTimeout   time.Duration
	SubscribeTimeout time.Duration
}

// FromEnv loads runtime transport configuration without any fixed broker
// address or durable/group names embedded in Go application defaults.
func FromEnv() Messaging {
	provider := strings.TrimSpace(os.Getenv(ProviderEnvironmentKey))
	if provider == "" {
		provider = ProviderNATS
	}
	return Messaging{
		Provider:         provider,
		NATSURL:          strings.TrimSpace(os.Getenv(NATSURLEnvironmentKey)),
		QueueGroupPrefix: strings.TrimSpace(os.Getenv(NATSQueueGroupPrefixEnvKey)),
		DurablePrefix:    strings.TrimSpace(os.Getenv(NATSDurablePrefixEnvironmentKey)),
		CloseTimeout:     DefaultCloseTimeout,
		AckWaitTimeout:   DefaultAckWaitTimeout,
		SubscribeTimeout: DefaultSubscribeTimeout,
	}
}

func (config Messaging) Validate() error {
	if strings.TrimSpace(config.Provider) == "" {
		return errors.New(RequiredProviderMessage)
	}
	if config.Provider != ProviderNATS {
		return nil
	} // Registry validates supported providers.
	if config.NATSURL == "" {
		return errors.New(RequiredNATSURLMessage)
	}
	if err := validateBrokerURL(config.NATSURL); err != nil {
		return err
	}
	if config.QueueGroupPrefix == "" {
		return errors.New(RequiredQueueGroupPrefixMessage)
	}
	if config.DurablePrefix == "" {
		return errors.New(RequiredDurablePrefixMessage)
	}
	return nil
}

// The Infrastructure service is the only broker client. Anonymous endpoints
// are never valid, and credentials may use plaintext only on loopback.
func validateBrokerURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Hostname() == "" ||
		(parsed.Scheme != NATSScheme && parsed.Scheme != TLSScheme) ||
		parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" ||
		parsed.ForceQuery {
		return errors.New(InvalidNATSURLMessage)
	}
	if parsed.User == nil || parsed.User.Username() == "" {
		return errors.New(NATSCredentialsMessage)
	}
	password, present := parsed.User.Password()
	if !present || password == "" {
		return errors.New(NATSPasswordMessage)
	}
	host := parsed.Hostname()
	ip := net.ParseIP(host)
	if parsed.Scheme != TLSScheme && !strings.EqualFold(host, LoopbackHostname) &&
		(ip == nil || !ip.IsLoopback()) {
		return errors.New(NATSTLSMessage)
	}
	return nil
}

func DefaultMessaging() Messaging { return FromEnv() }
