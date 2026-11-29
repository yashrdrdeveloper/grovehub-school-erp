package connection

import (
    dto "grovehub/services/integration/internal/app/dto/connection"
    "grovehub/services/integration/internal/app/entity"
)

// @Mapper connectionMapper
type ConnectionMapper interface {
	// @Mapping ID=connection.ID
	// @Mapping TenantID=connection.TenantID
	// @Mapping OwnerGID=connection.OwnerGID
	// @Mapping Provider=connection.Provider
	// @Mapping ExternalID=connection.ExternalID
	// @Mapping Status=connection.Status
	// @Mapping LastTestedAt=connection.LastTestedAt
	// @Mapping LastTestStatus=connection.LastTestStatus
	// @Mapping CreatedAt=connection.CreatedAt
	// @Mapping UpdatedAt=connection.UpdatedAt
	ToResponse(connection entity.Connection) dto.Connection
	// @Mapping ID=test.ID
	// @Mapping ConnectionID=test.ConnectionID
	// @Mapping Direction=test.Direction
	// @Mapping Status=test.Status
	// @Mapping Detail=test.Detail
	// @Mapping StartedAt=test.StartedAt
	// @Mapping CompletedAt=test.CompletedAt
	TestToResponse(test entity.ConnectionTest) dto.ConnectionTest
}
