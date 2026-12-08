package send

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
)

type Validator interface {
	SendRules() coreannotation.ValidationRules[dto.Send]
}
