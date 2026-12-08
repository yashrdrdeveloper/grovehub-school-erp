package entity_test

import (
	"encoding/json"
	"strings"
	"testing"

	"grovehub/services/integration/internal/app/entity"
)

func TestOAuthCredentialSecretsAreNotSerialized(t *testing.T) {
	values := []struct {
		name   string
		value  any
		secret string
	}{
		{
			name:   "OAuth state",
			value:  entity.OAuthState{Hash: "private-oauth-state-hash"},
			secret: "private-oauth-state-hash",
		},
		{
			name:   "OAuth credential",
			value:  entity.OAuthCredential{Ciphertext: []byte("private-oauth-ciphertext")},
			secret: "private-oauth-ciphertext",
		},
	}

	for _, test := range values {
		t.Run(test.name, func(t *testing.T) {
			encoded, err := json.Marshal(test.value)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(encoded), test.secret) {
				t.Errorf("serialized entity exposed secret %q: %s", test.secret, encoded)
			}
		})
	}
}
