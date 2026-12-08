package messaging

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"grovehub/services/infrastructure/internal/app/config/messaging/constants"
)

const ProviderNATS = constants.DefaultProvider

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
	provider := strings.TrimSpace(os.Getenv(constants.ProviderEnvironmentKey))
	if provider == "" {
		provider = ProviderNATS
	}
	return Messaging{
		Provider:         provider,
		NATSURL:          strings.TrimSpace(os.Getenv(constants.NATSURLEnvironmentKey)),
		QueueGroupPrefix: strings.TrimSpace(os.Getenv(constants.NATSQueueGroupPrefixEnvKey)),
		DurablePrefix:    strings.TrimSpace(os.Getenv(constants.NATSDurablePrefixEnvironmentKey)),
		CloseTimeout:     constants.DefaultCloseTimeout,
		AckWaitTimeout:   constants.DefaultAckWaitTimeout,
		SubscribeTimeout: constants.DefaultSubscribeTimeout,
	}
}

func (config Messaging) Validate() error {
	if strings.TrimSpace(config.Provider) == "" {
		return errors.New(constants.RequiredProviderMessage)
	}
	if config.Provider != ProviderNATS {
		return nil
	} // Registry validates supported providers.
	if config.NATSURL == "" {
		return errors.New(constants.RequiredNATSURLMessage)
	}
	if err := validateBrokerURL(config.NATSURL); err != nil {
		return err
	}
	if config.QueueGroupPrefix == "" {
		return errors.New(constants.RequiredQueueGroupPrefixMessage)
	}
	if config.DurablePrefix == "" {
		return errors.New(constants.RequiredDurablePrefixMessage)
	}
	return nil
}

// The Infrastructure service is the only broker client. Anonymous endpoints
// are never valid, and credentials may use plaintext only on loopback.
func validateBrokerURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Hostname() == "" ||
		(parsed.Scheme != constants.NATSScheme && parsed.Scheme != constants.TLSScheme) ||
		parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" ||
		parsed.ForceQuery {
		return errors.New(constants.InvalidNATSURLMessage)
	}
	if parsed.User == nil || parsed.User.Username() == "" {
		return errors.New(constants.NATSCredentialsMessage)
	}
	password, present := parsed.User.Password()
	if !present || password == "" {
		return errors.New(constants.NATSPasswordMessage)
	}
	host := parsed.Hostname()
	ip := net.ParseIP(host)
	if parsed.Scheme != constants.TLSScheme && !strings.EqualFold(host, constants.LoopbackHostname) &&
		(ip == nil || !ip.IsLoopback()) {
		return errors.New(constants.NATSTLSMessage)
	}
	return nil
}

func DefaultMessaging() Messaging { return FromEnv() }
