package mailreconciliation

import (
	"context"

	dto "grovehub/services/integration/internal/app/dto/mail"
)

// @Client reconciliationClient
type Client interface {
	// @RequestLine POST /restricted/mail/reconciliation/search
	Search(ctx context.Context, input dto.SearchHTTPRequest) (dto.Report, error)
}
