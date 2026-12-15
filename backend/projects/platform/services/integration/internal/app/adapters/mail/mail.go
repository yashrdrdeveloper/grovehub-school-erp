package mailprovider

import (
	"context"
	"io"
	"time"

	providers "grovehub/services/integration/internal/app/adapters"
	contracts "grovehub/services/integration/internal/app/adapters/contracts"
	dto "grovehub/services/integration/internal/app/adapters/dto"
	mailcontracts "grovehub/services/integration/internal/app/adapters/mail/contracts"
)

// Strategy describes a mail capability adapter; provider discovery stays generic.
// @Adapter
type Strategy interface {
	providers.Provider
	Register(actions contracts.ActionRegistry, oauth mailcontracts.OAuthRegistry) error
}

type Resolver interface {
	Resolve(providerID string, capability dto.Capability) (Strategy, error)
}

type Runtime struct {
	Registry contracts.Registry
	Actions  contracts.ActionRegistry
	OAuth    mailcontracts.OAuthRegistry
	Resolver Resolver
}

type Factory interface {
	Build(strategies ...Strategy) (Runtime, error)
}

// PushNotification contains the fields needed to process a mailbox change.
type PushNotification struct {
	EmailAddress string `json:"emailAddress"`
	HistoryID    string `json:"historyId"`
}

// Watcher is the optional mailbox watch capability.
type Watcher interface {
	Watch(context.Context, string, string) (string, time.Time, error)
}

// PushDecoder converts the configured provider webhook payload into a
// capability-neutral notification consumed by Integration.
type PushDecoder func(io.Reader) (PushNotification, error)
