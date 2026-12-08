package helpers

import (
	connectionconstants "grovehub/services/integration/internal/app/constants/domain"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	mailconstants "grovehub/services/integration/internal/app/providers/mailprovider/constants"
)

// ProbeAction identifies provider-neutral actions; adapters implement behavior.
func ProbeAction(direction string) (providerdto.Action, error) {
	switch direction {
	case connectionconstants.DirectionInbound:
		return mailconstants.MailList, nil
	case connectionconstants.DirectionOutbound:
		return mailconstants.MailSend, nil
	default:
		return "", providerhelpers.ErrInvalidActionInput
	}
}
