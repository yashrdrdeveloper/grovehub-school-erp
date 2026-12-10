package impl

import (
	"crypto/sha256"
	"encoding/hex"
	"gorm.io/gorm"
	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"

	mailcontracts "grovehub/services/integration/internal/app/providers/mailprovider/contracts"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	oauthcredentialrepo "grovehub/services/integration/internal/app/repository/oauthcredential"
	oauthstaterepo "grovehub/services/integration/internal/app/repository/oauthstate"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/oauth/strategies"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @Strategy
type oauthStrategy struct {
	repository  connectionrepo.ConnectionRepository
	db          *gorm.DB
	events      infrastructure.EventStore
	states      oauthstaterepo.Repository
	credentials oauthcredentialrepo.Repository
	oauth       mailcontracts.OAuthRegistry
	cipher      connectionhelpers.TokenCipher
	validator   connectionvalidator.ConnectionValidator
}

var _ strategies.Strategy = (*oauthStrategy)(nil)

func New(db *gorm.DB, events infrastructure.EventStore, repository connectionrepo.ConnectionRepository, states oauthstaterepo.Repository, credentials oauthcredentialrepo.Repository, oauth mailcontracts.OAuthRegistry, cipher connectionhelpers.TokenCipher, validator connectionvalidator.ConnectionValidator) strategies.Strategy {
	return &oauthStrategy{db: db, events: events, repository: repository, states: states, credentials: credentials, oauth: oauth, cipher: cipher, validator: validator}
}

func hashState(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
