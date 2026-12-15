package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	maildto "grovehub/services/integration/internal/app/adapters/mail/dto"
	"grovehub/services/integration/internal/app/validators/connection"
	"grovehub/services/integration/internal/app/validators/connection/helpers"
)

type connectionValidator struct{}

var _ connection.ConnectionValidator = (*connectionValidator)(nil)

func NewConnectionValidator() connection.ConnectionValidator { return &connectionValidator{} }

func (v *connectionValidator) PairRules() coreannotation.ValidationRules[connection.PairInput] {
	return coreannotation.ValidationRules[connection.PairInput]{Validate: helpers.ValidatePair}
}

func (v *connectionValidator) CreateRules() coreannotation.ValidationRules[connection.CreateInput] {
	return coreannotation.ValidationRules[connection.CreateInput]{Validate: helpers.ValidateCreate}
}

func (*connectionValidator) BeginOAuthRules() coreannotation.ValidationRules[connection.PairInput] {
	return coreannotation.ValidationRules[connection.PairInput]{Validate: helpers.ValidatePair}
}

func (*connectionValidator) FinishOAuthRules() coreannotation.ValidationRules[connection.OAuthFinishInput] {
	return coreannotation.ValidationRules[connection.OAuthFinishInput]{Validate: helpers.ValidateFinishOAuth}
}

func (*connectionValidator) TestRules() coreannotation.ValidationRules[connection.TestInput] {
	return coreannotation.ValidationRules[connection.TestInput]{Normalize: helpers.NormalizeTest, Validate: helpers.ValidateTest}
}

func (*connectionValidator) WatchRules() coreannotation.ValidationRules[connection.PairInput] {
	return coreannotation.ValidationRules[connection.PairInput]{Validate: helpers.ValidatePair}
}

func (*connectionValidator) ListTestsRules() coreannotation.ValidationRules[connection.PairInput] {
	return coreannotation.ValidationRules[connection.PairInput]{Validate: helpers.ValidatePair}
}

func (*connectionValidator) ActionRules() coreannotation.ValidationRules[connection.ActionInput] {
	return coreannotation.ValidationRules[connection.ActionInput]{Normalize: helpers.NormalizeAction, Validate: helpers.ValidateAction}
}

func (*connectionValidator) MailSendRules() coreannotation.ValidationRules[maildto.Send] {
	return coreannotation.ValidationRules[maildto.Send]{Validate: helpers.ValidateMailSend}
}
