package readmodel

import (
	"context"
	"errors"
	"time"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	client "grovehub/services/registry/client/authorization"
)

var ErrNotFound = errors.New("registry authorization projection not found")

type Credential struct {
	WorkloadID        string
	CallerProjectID   string
	Issuer            string
	Subject           string
	PublicKey         []byte
	ValidFrom         time.Time
	ValidUntil        time.Time
	WorkloadUpdatedAt time.Time
	GrantCreatedAt    time.Time
	AllowDelegation   bool
}

// Reader provides consistent read-only projections across Registry entities.
type Reader interface {
	Resolve(context.Context, string, scope.Target, string, bool) (Credential, error)
	TenantState(context.Context, string, string) (client.TenantState, error)
	TenantStateByTenant(context.Context, string) (session.TenantState, error)
}
