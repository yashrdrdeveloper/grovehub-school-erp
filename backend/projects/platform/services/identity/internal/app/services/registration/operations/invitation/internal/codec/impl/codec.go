package impl

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	errorconstants "grovehub/services/identity/internal/app/constants/error"

	constants "grovehub/services/identity/internal/app/constants/authentication"
	dto "grovehub/services/identity/internal/app/dto/invitation"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation/internal/codec"
)

type Codec struct {
	key []byte
}

var _ codec.Codec = (*Codec)(nil)

func New(key []byte) codec.Codec {
	return &Codec{key: append([]byte(nil), key...)}
}

func (ciphertext *Codec) Encrypt(accountID string, content dto.Content) ([]byte, []byte, error) {
	if ciphertext == nil || len(ciphertext.key) != constants.EncryptionKeyBytes {
		return nil, nil, errors.New(errorconstants.InvitationEncryptionUnavailableMessage)
	}
	plain, err := json.Marshal(content)
	if err != nil {
		return nil, nil, err
	}
	block, err := aes.NewCipher(ciphertext.key)
	if err != nil {
		return nil, nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	return nonce, aead.Seal(nil, nonce, plain, []byte(accountID)), nil
}

func (ciphertext *Codec) Decrypt(invitation entity.Invitation) (dto.Content, error) {
	if ciphertext == nil || len(ciphertext.key) != constants.EncryptionKeyBytes {
		return dto.Content{}, errors.New(errorconstants.MailEncryptionKeyUnavailableMessage)
	}
	block, err := aes.NewCipher(ciphertext.key)
	if err != nil {
		return dto.Content{}, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return dto.Content{}, err
	}
	if len(invitation.Nonce) != aead.NonceSize() {
		return dto.Content{}, errors.New(errorconstants.InvalidInvitationNonceMessage)
	}
	plain, err := aead.Open(nil, invitation.Nonce, invitation.Ciphertext, []byte(invitation.AccountID))
	if err != nil {
		return dto.Content{}, err
	}
	var data dto.Content
	if err := json.Unmarshal(plain, &data); err != nil {
		return dto.Content{}, errors.New(errorconstants.InvalidInvitationContentMessage)
	}
	return data, nil
}
