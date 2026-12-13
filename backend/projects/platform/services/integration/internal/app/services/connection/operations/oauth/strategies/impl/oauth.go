package impl

import (
	"crypto/sha256"
	"encoding/hex"
	coredatabase "grovehub/libs/core/database"
	connectionevents "grovehub/services/integration/internal/app/events/producers/connection"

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
	unit        coredatabase.UnitOfWork
	events      connectionevents.ActivityProducer
	states      oauthstaterepo.Repository
	credentials oauthcredentialrepo.Repository
	oauth       mailcontracts.OAuthRegistry
	cipher      connectionhelpers.TokenCipher
	validator   connectionvalidator.ConnectionValidator
}

var _ strategies.Strategy = (*oauthStrategy)(nil)

func New(unit coredatabase.UnitOfWork, events connectionevents.ActivityProducer, repository connectionrepo.ConnectionRepository, states oauthstaterepo.Repository, credentials oauthcredentialrepo.Repository, oauth mailcontracts.OAuthRegistry, cipher connectionhelpers.TokenCipher, validator connectionvalidator.ConnectionValidator) strategies.Strategy {
	return &oauthStrategy{unit: unit, events: events, repository: repository, states: states, credentials: credentials, oauth: oauth, cipher: cipher, validator: validator}
}

func hashState(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
