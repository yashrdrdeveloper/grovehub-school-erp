package helpers

import (
	connectionconstants "grovehub/services/integration/internal/app/constants/domain"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
	mailconstants "grovehub/services/integration/internal/app/providers/mailprovider/constants"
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
