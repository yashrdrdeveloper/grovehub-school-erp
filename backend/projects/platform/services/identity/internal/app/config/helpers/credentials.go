package helpers

import (
	"encoding/base64"
	"strings"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/config/constants"
)

func AdminIDs(value string) map[string]bool {
	ids := make(map[string]bool)
	for _, entry := range strings.Split(value, ",") {
		id, err := uuid.Parse(strings.TrimSpace(entry))
		if err == nil && utils.IsNotEqual(id, uuid.Nil) {
			ids[id.String()] = true
		}
	}
	return ids
}

func EncryptionKey(value string) []byte {
	key, err := base64.StdEncoding.DecodeString(value)
	if err != nil || utils.IsNotEqual(len(key), constants.KeySize) {
		return nil
	}
	return key
}
