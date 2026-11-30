package authorization

import "time"

// Credential is an internal lookup result. It contains only public material.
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
