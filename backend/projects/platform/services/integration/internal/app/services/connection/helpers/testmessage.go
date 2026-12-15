package helpers

import (
	providerdto "grovehub/services/integration/internal/app/adapters/dto"
	mailconstants "grovehub/services/integration/internal/app/adapters/mail/constants"
	connectionconstants "grovehub/services/integration/internal/app/constants/domain"
)

// ProbeAction identifies provider-neutral actions; adapters implement behavior.
func ProbeAction(direction string) providerdto.Action {
	switch direction {
	case connectionconstants.DirectionInbound:
		return mailconstants.MailList
	case connectionconstants.DirectionOutbound:
		return mailconstants.MailSend
	default:
		return ""
	}
}
