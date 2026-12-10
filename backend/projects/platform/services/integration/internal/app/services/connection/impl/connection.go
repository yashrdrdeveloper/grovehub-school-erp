// Package impl assembles Connection use-case operations, following Foundation.
package impl

import (
	"context"
	"encoding/json"
	"errors"
	"gorm.io/gorm"
	errorconstants "grovehub/services/integration/internal/app/constants/error"

	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	eventproducer "grovehub/services/integration/internal/app/events/producers/connection"
	"grovehub/services/integration/internal/app/externalService/mail/gmail"
	"grovehub/services/integration/internal/app/externalService/mail/outlook"
	connectionmapper "grovehub/services/integration/internal/app/mappers/connection"
	providercontracts "grovehub/services/integration/internal/app/providers/contracts"
	mailcontracts "grovehub/services/integration/internal/app/providers/mailprovider/contracts"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	connectiontestimpl "grovehub/services/integration/internal/app/repository/connectiontest/impl"
	oauthcredentialimpl "grovehub/services/integration/internal/app/repository/oauthcredential/impl"
	oauthstateimpl "grovehub/services/integration/internal/app/repository/oauthstate/impl"
	sendermailimpl "grovehub/services/integration/internal/app/repository/systemmailsender/impl"
	watchrepo "grovehub/services/integration/internal/app/repository/webhooksubscription"
	connectionservices "grovehub/services/integration/internal/app/services/connection"
	helpers "grovehub/services/integration/internal/app/services/connection/helpers"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"

	action "grovehub/services/integration/internal/app/services/connection/operations/action"
	"grovehub/services/integration/internal/app/services/connection/operations/action/delivery"
	actionimpl "grovehub/services/integration/internal/app/services/connection/operations/action/strategies/impl"
	create "grovehub/services/integration/internal/app/services/connection/operations/create"
	createimpl "grovehub/services/integration/internal/app/services/connection/operations/create/strategies/impl"
	disconnect "grovehub/services/integration/internal/app/services/connection/operations/disconnect"
	disconnectimpl "grovehub/services/integration/internal/app/services/connection/operations/disconnect/strategies/impl"
	get "grovehub/services/integration/internal/app/services/connection/operations/get"
	getimpl "grovehub/services/integration/internal/app/services/connection/operations/get/strategies/impl"
	list "grovehub/services/integration/internal/app/services/connection/operations/list"
	listimpl "grovehub/services/integration/internal/app/services/connection/operations/list/strategies/impl"
	oauth "grovehub/services/integration/internal/app/services/connection/operations/oauth"
	oauthimpl "grovehub/services/integration/internal/app/services/connection/operations/oauth/strategies/impl"
	test "grovehub/services/integration/internal/app/services/connection/operations/test"
	testimpl "grovehub/services/integration/internal/app/services/connection/operations/test/strategies/impl"
	watch "grovehub/services/integration/internal/app/services/connection/operations/watch"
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
	*create.CreateOperation
	*get.GetOperation
	*list.ListOperation
	*disconnect.DisconnectOperation
	*oauth.OAuthOperation
	*action.ActionOperation
	*test.TestOperation
	*watch.WatchOperation
}

var _ connectionservices.ConnectionService = (*ConnectionService)(nil)

func (s *ConnectionService) SendSystemMail(ctx context.Context, tenant string, input connectiondto.SystemMailRequest) (connectiondto.SystemMailReceipt, error) {
	if len(input.Recipients) == 0 || input.Subject == "" || (input.HTMLBody == "" && input.TextBody == "") {
		return connectiondto.SystemMailReceipt{}, errors.New(errorconstants.InvalidSystemMailRequestMessage)
	}
	body := struct {
		HTML string `json:"html,omitempty"`
		Text string `json:"text,omitempty"`
	}{HTML: input.HTMLBody, Text: input.TextBody}
	payload, err := json.Marshal(struct {
		DeliveryID string   `json:"deliveryId,omitempty"`
		To         []string `json:"to"`
		Subject    string   `json:"subject"`
		Body       any      `json:"body"`
	}{DeliveryID: input.DeliveryID, To: input.Recipients, Subject: input.Subject, Body: body})
	if err != nil {
		return connectiondto.SystemMailReceipt{}, err
	}
	if _, err := s.ExecuteSystemMail(ctx, tenant, payload); err != nil {
		return connectiondto.SystemMailReceipt{}, err
	}
	return connectiondto.SystemMailReceipt{Accepted: true}, nil
}

func NewConnectionService(db *gorm.DB, events infrastructure.EventStore, repository connectionrepo.ConnectionRepository, watchRepository watchrepo.WatchRepository, registry providercontracts.Registry, actions providercontracts.ActionRegistry, oauthRegistry mailcontracts.OAuthRegistry, gmailClient *gmail.Client, outlookClient *outlook.Client, encryptionKey []byte, pushTopic string, producer eventproducer.ChangedProducer, validator connectionvalidator.ConnectionValidator, mapper connectionmapper.ConnectionMapper, dispatchers ...*delivery.Dispatcher) (connectionservices.ConnectionService, error) {
	cipher, err := helpers.NewTokenCipher(encryptionKey)
	if err != nil && (gmailClient != nil || outlookClient != nil) {
		return nil, err
	}

	states := oauthstateimpl.New(db)
	credentials := oauthcredentialimpl.New(db)
	tests := connectiontestimpl.New(db)
	senders := sendermailimpl.New(db)
	oauthOperation := oauth.New(oauthimpl.New(db, events, repository, states, credentials, oauthRegistry, cipher, validator))
	return &ConnectionService{
		CreateOperation:     create.New(createimpl.New(db, events, repository, registry, validator, mapper)),
		GetOperation:        get.New(getimpl.New(repository, validator, mapper)),
		ListOperation:       list.New(listimpl.New(repository, validator, mapper)),
		DisconnectOperation: disconnect.New(disconnectimpl.New(db, events, repository, credentials, states, validator, mapper)),
		OAuthOperation:      oauthOperation,
		ActionOperation:     action.New(actionimpl.New(db, events, repository, senders, actions, oauthOperation, validator, dispatchers...)),
		TestOperation:       test.New(testimpl.New(db, events, repository, tests, actions, oauthOperation, mapper, validator)),
		WatchOperation:      watch.New(watchimpl.New(repository, watchRepository, gmailClient, pushTopic, producer, oauthOperation, validator)),
	}, nil
}
