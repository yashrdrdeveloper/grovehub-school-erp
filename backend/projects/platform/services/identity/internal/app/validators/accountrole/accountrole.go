// Package accountrole defines the account-role validator contract.
package accountrole

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
)

// Validator normalizes account-role inputs without granting mutation authority.
type Validator interface {
	GetRules() coreannotation.ValidationRules[dto.GetRequest]
	PreviewRules() coreannotation.ValidationRules[dto.PreviewRequest]
	ReplaceRules() coreannotation.ValidationRules[dto.Replace]
}
