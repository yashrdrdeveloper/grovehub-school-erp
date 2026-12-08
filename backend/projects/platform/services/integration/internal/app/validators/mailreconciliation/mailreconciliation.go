package mailreconciliation

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/integration/client/mail"
)

type Validator interface {
	SearchRules() coreannotation.ValidationRules[dto.SearchRequest]
}
