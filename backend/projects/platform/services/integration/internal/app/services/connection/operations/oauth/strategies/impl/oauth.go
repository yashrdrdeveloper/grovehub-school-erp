package impl

import (
	"crypto/sha256"
	"encoding/hex"

	mailcontracts "grovehub/services/integration/internal/app/providers/mailprovider/contracts"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/oauth/strategies"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @Strategy
type oauthStrategy struct {
	repository connectionrepo.ConnectionRepository
	oauth      mailcontracts.OAuthRegistry
	cipher     connectionhelpers.TokenCipher
	validator  connectionvalidator.ConnectionValidator
}

var _ strategies.Strategy = (*oauthStrategy)(nil)

func New(repository connectionrepo.ConnectionRepository, oauth mailcontracts.OAuthRegistry, cipher connectionhelpers.TokenCipher, validator connectionvalidator.ConnectionValidator) strategies.Strategy {
	return &oauthStrategy{repository: repository, oauth: oauth, cipher: cipher, validator: validator}
}

func hashState(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
