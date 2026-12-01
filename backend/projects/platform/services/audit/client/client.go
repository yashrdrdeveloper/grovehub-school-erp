// Package client exposes Audit HTTP client capabilities by resource.
package client

import (
	"grovehub/services/audit/client/projectactivity"
	"grovehub/services/audit/client/receipt"
)

// Client groups HTTP capabilities only. Event publication is separately
// constructed with a source-bound policy and transactional event store.
type Client interface {
	ProjectActivity() projectactivity.Client
	Receipt() receipt.Client
}
