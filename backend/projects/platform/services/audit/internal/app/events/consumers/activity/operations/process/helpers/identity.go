package helpers

import (
	"github.com/google/uuid"
	"grovehub/services/audit/internal/app/constants/events"
)

var identityNamespace = uuid.MustParse(events.IdentityNamespace)

func fromKey(key []byte) string {
	return uuid.NewSHA1(identityNamespace, key).String()
}
