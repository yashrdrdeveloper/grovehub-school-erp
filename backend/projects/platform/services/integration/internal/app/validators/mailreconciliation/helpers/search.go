package helpers

import (
	"strings"

	"github.com/google/uuid"

	"grovehub/services/integration/client/mail"
	communicationconstants "grovehub/services/integration/internal/app/constants/communication"
)

func NormalizeSearch(input mail.SearchRequest) (mail.SearchRequest, error) {
	if input.After == "" {
		input.After = uuid.Nil.String()
	}
	return input, nil
}

func ValidateSearch(input mail.SearchRequest) error {
	if input.TenantID == "" || strings.TrimSpace(input.TenantID) != input.TenantID ||
		input.Limit < communicationconstants.MinimumReceiptPageSize || input.Limit > communicationconstants.MaximumReceiptPageSize {
		return mail.ErrInvalidScope
	}
	id, err := uuid.Parse(input.After)
	if err != nil || id.String() != input.After {
		return mail.ErrInvalidScope
	}
	return nil
}
