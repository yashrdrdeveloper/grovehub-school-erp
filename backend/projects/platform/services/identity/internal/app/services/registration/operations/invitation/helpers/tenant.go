package helpers

import (
	"errors"
	errorconstants "grovehub/services/identity/internal/app/constants/error"

	"grovehub/libs/platform/session"
	constants "grovehub/services/identity/internal/app/constants/authentication"
)

// TenantDeliveryDecision evaluates delivery eligibility. An unavailable registry cannot establish permanent ineligibility. Retain
// the job for retry. A verified stale or disabled proof must never be sent.
func TenantDeliveryDecision(state session.TenantState, err error, issued int64) (string, error) {
	if err != nil {
		return "", err
	}
	if state.Generation < 1 {
		return "", errors.New(errorconstants.TenantGenerationUnavailableMessage)
	}
	if issued != state.Generation {
		return constants.InvalidProof, nil
	}
	if !state.Active {
		return constants.AccountIneligible, nil
	}
	return "", nil
}
