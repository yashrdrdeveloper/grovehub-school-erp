// Package client exposes Audit HTTP client capabilities by resource.
package client

import (
	"grovehub/services/audit/client/projectactivity"
	"grovehub/services/audit/client/receipt"
)

type Client interface {
	ProjectActivity() projectactivity.Client
	Receipt() receipt.Client
}
