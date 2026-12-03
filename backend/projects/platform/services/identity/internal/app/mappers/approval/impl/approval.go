package impl

import (
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval"
)

type Mapper struct{}

var _ approvalmapper.Mapper = (*Mapper)(nil)

func New() approvalmapper.Mapper {
	return &Mapper{}
}

// ToDetail retains the embedded summary and copies the payload defensively.
// The mapper generator does not support embedded destination fields.
func (mapper *Mapper) ToDetail(request entity.ApprovalRequest) dto.Detail {
	return dto.Detail{
		Summary:  mapper.ToSummary(request),
		PolicyID: request.PolicyID,
		Intent:   append([]byte(nil), request.Payload...),
		Reason:   request.Reason,
	}
}
