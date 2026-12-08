package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
	contract "grovehub/services/integration/internal/app/providers/mailprovider/validators/send"
	"grovehub/services/integration/internal/app/providers/mailprovider/validators/send/helpers"
)

// @Validator
type MailSendValidator struct{}

var _ contract.Validator = (*MailSendValidator)(nil)

func NewMailSendValidator() contract.Validator { return &MailSendValidator{} }

func (*MailSendValidator) SendRules() coreannotation.ValidationRules[dto.Send] {
	return coreannotation.ValidationRules[dto.Send]{Validate: helpers.ValidateSend}
}
