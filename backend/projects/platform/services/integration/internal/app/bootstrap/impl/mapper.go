package impl

import (
	connectionmapper "grovehub/services/integration/internal/app/mappers/connection"
	mapperimpl "grovehub/services/integration/internal/app/mappers/connection/impl"
)

func newMapper() connectionmapper.ConnectionMapper { return mapperimpl.NewConnectionMapper() }
