// Package mailreconciliation exposes the authenticated HTTP diagnostic contract.
package mailreconciliation

import (
	"context"

	dto "grovehub/services/integration/internal/app/dto/mail"
)

type SearchRequest = dto.SearchHTTPRequest
type Report = dto.Report

// @Client reconciliationClient
type Client interface {
	// @RequestLine POST /restricted/mail/reconciliation/search
	Search(ctx context.Context, input dto.SearchHTTPRequest) (dto.Report, error)
}
