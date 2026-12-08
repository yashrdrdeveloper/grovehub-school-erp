package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/integration/client/mail"
	contract "grovehub/services/integration/internal/app/validators/mailreconciliation"
	"grovehub/services/integration/internal/app/validators/mailreconciliation/helpers"
)

// @Validator
type MailReconciliationValidator struct{}

var _ contract.Validator = (*MailReconciliationValidator)(nil)

func NewMailReconciliationValidator() contract.Validator { return &MailReconciliationValidator{} }

func (*MailReconciliationValidator) SearchRules() coreannotation.ValidationRules[dto.SearchRequest] {
	return coreannotation.ValidationRules[dto.SearchRequest]{Normalize: helpers.NormalizeSearch, Validate: helpers.ValidateSearch}
}
