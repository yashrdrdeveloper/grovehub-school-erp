package impl

import mapper "grovehub/services/integration/internal/app/mappers/connection"

type connectionMapper struct{}

var _ mapper.ConnectionMapper = (*connectionMapper)(nil)

func NewConnectionMapper() mapper.ConnectionMapper {
	return &connectionMapper{}
}
