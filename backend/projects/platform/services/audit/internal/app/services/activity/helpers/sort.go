package helpers

import (
	"time"

	fields "grovehub/services/audit/internal/app/constants/search"
	"grovehub/services/audit/internal/app/entity"
)

func sortValue(item entity.Activity, field string) string {
	switch field {
	case fields.AuditID:
		return item.AuditID
	case fields.IngestedAt:
		return item.IngestedAt.UTC().Format(time.RFC3339Nano)
	case fields.AssetType:
		return item.AssetType
	case fields.Operation:
		return item.Operation
	case fields.Source:
		return item.Source
	case fields.AuditType:
		return item.AuditType
	default:
		return item.OccurredAt.UTC().Format(time.RFC3339Nano)
	}
}
