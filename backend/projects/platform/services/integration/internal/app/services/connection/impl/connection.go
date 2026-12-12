// Package impl assembles Connection use-case operations, following Foundation.
package impl

import (
	coredatabase "grovehub/libs/core/database"
	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"
	eventproducer "grovehub/services/integration/internal/app/events/producers/connection"
	"grovehub/services/integration/internal/app/externalService/mail/gmail"
	"grovehub/services/integration/internal/app/externalService/mail/outlook"
	connectionmapper "grovehub/services/integration/internal/app/mappers/connection"
	providercontracts "grovehub/services/integration/internal/app/providers/contracts"
	mailcontracts "grovehub/services/integration/internal/app/providers/mailprovider/contracts"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	connectiontestrepo "grovehub/services/integration/internal/app/repository/connectiontest"
	oauthcredentialrepo "grovehub/services/integration/internal/app/repository/oauthcredential"
	oauthstaterepo "grovehub/services/integration/internal/app/repository/oauthstate"
	sendermailrepo "grovehub/services/integration/internal/app/repository/systemmailsender"
	watchrepo "grovehub/services/integration/internal/app/repository/webhooksubscription"
	connectionservices "grovehub/services/integration/internal/app/services/connection"
	helpers "grovehub/services/integration/internal/app/services/connection/helpers"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"

	action "grovehub/services/integration/internal/app/services/connection/operations/action"
	"grovehub/services/integration/internal/app/services/connection/operations/action/delivery"
	actionoperationimpl "grovehub/services/integration/internal/app/services/connection/operations/action/impl"
	actionimpl "grovehub/services/integration/internal/app/services/connection/operations/action/strategies/impl"
	create "grovehub/services/integration/internal/app/services/connection/operations/create"
	createoperationimpl "grovehub/services/integration/internal/app/services/connection/operations/create/impl"
	createimpl "grovehub/services/integration/internal/app/services/connection/operations/create/strategies/impl"
	disconnect "grovehub/services/integration/internal/app/services/connection/operations/disconnect"
	disconnectoperationimpl "grovehub/services/integration/internal/app/services/connection/operations/disconnect/impl"
	disconnectimpl "grovehub/services/integration/internal/app/services/connection/operations/disconnect/strategies/impl"
	get "grovehub/services/integration/internal/app/services/connection/operations/get"
	getoperationimpl "grovehub/services/integration/internal/app/services/connection/operations/get/impl"
	getimpl "grovehub/services/integration/internal/app/services/connection/operations/get/strategies/impl"
	list "grovehub/services/integration/internal/app/services/connection/operations/list"
	listoperationimpl "grovehub/services/integration/internal/app/services/connection/operations/list/impl"
	listimpl "grovehub/services/integration/internal/app/services/connection/operations/list/strategies/impl"
	oauth "grovehub/services/integration/internal/app/services/connection/operations/oauth"
	oauthoperationimpl "grovehub/services/integration/internal/app/services/connection/operations/oauth/impl"
	oauthimpl "grovehub/services/integration/internal/app/services/connection/operations/oauth/strategies/impl"
	sendmail "grovehub/services/integration/internal/app/services/connection/operations/sendmail"
	sendmailimpl "grovehub/services/integration/internal/app/services/connection/operations/sendmail/impl"
	test "grovehub/services/integration/internal/app/services/connection/operations/test"
	testoperationimpl "grovehub/services/integration/internal/app/services/connection/operations/test/impl"
	testimpl "grovehub/services/integration/internal/app/services/connection/operations/test/strategies/impl"
	watch "grovehub/services/integration/internal/app/services/connection/operations/watch"
	watchoperationimpl "grovehub/services/integration/internal/app/services/connection/operations/watch/impl"
	watchimpl "grovehub/services/integration/internal/app/services/connection/operations/watch/strategies/impl"
)

var (
	ErrInvalidConnection  = helpers.ErrInvalidConnection
	ErrConnectionNotReady = helpers.ErrConnectionNotReady
	ErrOAuthUnavailable   = helpers.ErrOAuthUnavailable
	ErrOAuthInvalid       = helpers.ErrOAuthInvalid
	ErrConnectionInactive = helpers.ErrConnectionInactive
	ErrPushUnavailable    = helpers.ErrPushUnavailable
)

// @Service
type ConnectionService struct {
	create.CreateOperation
	get.GetOperation
	list.ListOperation
	disconnect.DisconnectOperation
	oauth.OAuthOperation
	action.ActionOperation
	sendmail.SendMailOperation
	test.TestOperation
	watch.WatchOperation
}

var _ connectionservices.ConnectionService = (*ConnectionService)(nil)

func NewConnectionService(unit coredatabase.UnitOfWork, events infrastructure.EventStore, repository connectionrepo.ConnectionRepository, states oauthstaterepo.Repository, credentials oauthcredentialrepo.Repository, tests connectiontestrepo.Repository, senders sendermailrepo.Repository, watchRepository watchrepo.WatchRepository, registry providercontracts.Registry, actions providercontracts.ActionRegistry, oauthRegistry mailcontracts.OAuthRegistry, gmailClient *gmail.Client, outlookClient *outlook.Client, encryptionKey []byte, pushTopic string, producer eventproducer.ChangedProducer, validator connectionvalidator.ConnectionValidator, mapper connectionmapper.ConnectionMapper, dispatchers ...*delivery.Dispatcher) (connectionservices.ConnectionService, error) {
	cipher, err := helpers.NewTokenCipher(encryptionKey)
	if err != nil && (gmailClient != nil || outlookClient != nil) {
		return nil, err
	}

	oauthOperation := oauthoperationimpl.New(oauthimpl.New(unit, events, repository, states, credentials, oauthRegistry, cipher, validator))
	actionOperation := actionoperationimpl.New(actionimpl.New(unit, events, repository, senders, actions, oauthOperation, validator, dispatchers...))
	return &ConnectionService{
		CreateOperation:     createoperationimpl.New(createimpl.New(unit, events, repository, registry, validator, mapper)),
		GetOperation:        getoperationimpl.New(getimpl.New(repository, validator, mapper)),
		ListOperation:       listoperationimpl.New(listimpl.New(repository, validator, mapper)),
		DisconnectOperation: disconnectoperationimpl.New(disconnectimpl.New(unit, events, repository, credentials, states, validator, mapper)),
		OAuthOperation:      oauthOperation,
		ActionOperation:     actionOperation,
		SendMailOperation:   sendmailimpl.New(actionOperation),
		TestOperation:       testoperationimpl.New(testimpl.New(unit, events, repository, tests, actions, oauthOperation, mapper, validator)),
		WatchOperation:      watchoperationimpl.New(watchimpl.New(repository, watchRepository, gmailClient, pushTopic, producer, oauthOperation, validator)),
	}, nil
}
