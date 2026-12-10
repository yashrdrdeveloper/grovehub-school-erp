package entity_test

import (
	"encoding/json"
	"strings"
	"testing"

	"grovehub/services/identity/internal/app/entity"
)

func TestCredentialAndSessionSecretsAreNotSerialized(t *testing.T) {
	values := []struct {
		name    string
		value   any
		secrets []string
	}{
		{
			name:    "password credential",
			value:   entity.PasswordCredential{PasswordHash: "private-password-hash"},
			secrets: []string{"private-password-hash"},
		},
		{
			name:    "password token",
			value:   entity.PasswordToken{TokenHash: "private-password-token-hash"},
			secrets: []string{"private-password-token-hash"},
		},
		{
			name:    "invitation",
			value:   entity.Invitation{Ciphertext: []byte("private-invitation-ciphertext"), Nonce: []byte("private-invitation-nonce")},
			secrets: []string{"private-invitation-ciphertext", "private-invitation-nonce"},
		},
		{
			name:    "session",
			value:   entity.Session{AccessHash: "private-access-hash", RefreshHash: "private-refresh-hash"},
			secrets: []string{"private-access-hash", "private-refresh-hash"},
		},
	}

	for _, test := range values {
		t.Run(test.name, func(t *testing.T) {
			encoded, err := json.Marshal(test.value)
			if err != nil {
				t.Fatal(err)
			}
			for _, secret := range test.secrets {
				if strings.Contains(string(encoded), secret) {
					t.Errorf("serialized entity exposed secret %q: %s", secret, encoded)
				}
			}
		})
	}
}
