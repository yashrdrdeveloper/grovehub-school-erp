package identity

import (
	"encoding/json"

	"github.com/google/uuid"

	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/dto/producer"
)

var namespace = uuid.MustParse(events.IdentityNamespace)

func FromKey(key []byte) string {
	return uuid.NewSHA1(namespace, key).String()
}

func VersionEventID(projectID string, data producer.Activity) string {
	key, _ := json.Marshal([]any{events.VersionedSource, projectID, data.TenantID, data.Source, data.AssetType, data.AssetID, data.Operation, data.AssetVersion})
	return FromKey(key)
}
