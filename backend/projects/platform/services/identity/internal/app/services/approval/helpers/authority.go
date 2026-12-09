package helpers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	accountdto "grovehub/services/identity/internal/app/dto/accountrole"
	dto "grovehub/services/identity/internal/app/dto/approval"
)

func AssignmentReplacement(intent dto.AssignmentIntent) accountdto.Replace {
	return accountdto.Replace{Version: intent.Version, PrimaryRoleID: intent.PrimaryRoleID, SecondaryRoleIDs: intent.SecondaryRoleIDs}
}

func EncodeIntent(intent any) ([]byte, string, error) {
	payload, err := json.Marshal(intent)
	if err != nil {
		return nil, "", err
	}
	digest := sha256.Sum256(payload)
	return payload, hex.EncodeToString(digest[:]), nil
}
