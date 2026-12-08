package codec

import (
	"grovehub/services/identity/internal/app/entity"
	invitationservice "grovehub/services/identity/internal/app/services/registration/operations/invitation"
)

type Codec interface {
	Encrypt(accountID string, content invitationservice.Content) ([]byte, []byte, error)
	Decrypt(value entity.Invitation) (invitationservice.Content, error)
}
