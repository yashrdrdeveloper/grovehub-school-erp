package codec

import (
	dto "grovehub/services/identity/internal/app/dto/invitation"
	"grovehub/services/identity/internal/app/entity"
)

type Codec interface {
	Encrypt(accountID string, content dto.Content) ([]byte, []byte, error)
	Decrypt(invitation entity.Invitation) (dto.Content, error)
}
