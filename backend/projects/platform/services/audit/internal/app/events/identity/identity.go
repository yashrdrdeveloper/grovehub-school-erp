package identity

import (
	"github.com/google/uuid"

	"grovehub/services/audit/internal/app/constants/events"
)

var namespace = uuid.MustParse(events.IdentityNamespace)

func FromKey(key []byte) string {
	return uuid.NewSHA1(namespace, key).String()
}
