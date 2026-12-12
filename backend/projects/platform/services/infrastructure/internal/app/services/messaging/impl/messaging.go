// Package impl composes independent Messaging operations, like Foundation PersonService.
package impl

import (
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	client "grovehub/services/infrastructure/client/messaging"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	messagingservice "grovehub/services/infrastructure/internal/app/services/messaging"
	consume "grovehub/services/infrastructure/internal/app/services/messaging/operations/consume"
	consumeimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/consume/impl"
	consumestrategyimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/consume/strategies/impl"
	health "grovehub/services/infrastructure/internal/app/services/messaging/operations/health"
	healthimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/health/impl"
	healthstrategyimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/health/strategies/impl"
	publish "grovehub/services/infrastructure/internal/app/services/messaging/operations/publish"
	publishimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/publish/impl"
	publishstrategyimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/publish/strategies/impl"
	"grovehub/services/infrastructure/internal/app/services/messaging/strategies"
)

// @Service
type MessagingService struct {
	publish.PublishOperation
	consume.ConsumeOperation
	health.HealthOperation
	provider strategies.Strategy
}

var _ messagingservice.Service = (*MessagingService)(nil)

func NewMessagingService(provider string, registry *strategies.Registry[strategies.Strategy], store client.EventStore) (messagingservice.Service, error) {
	if utils.IsNull(registry) {
		return nil, coreerrors.NewError(errorcode.MessagingProviderUnavailable)
	}
	transport, err := registry.Resolve(provider)
	if err != nil || utils.IsNull(transport) {
		if err == nil {
			err = coreerrors.NewError(errorcode.MessagingProviderUnavailable)
		}
		return nil, coreerrors.Wrap(errorcode.MessagingProviderUnavailable, err)
	}
	return &MessagingService{
		PublishOperation: publishimpl.New(publishstrategyimpl.New(transport, store)),
		ConsumeOperation: consumeimpl.New(consumestrategyimpl.New(transport)),
		HealthOperation:  healthimpl.New(healthstrategyimpl.New(transport)),
		provider:         transport,
	}, nil
}

func (service *MessagingService) Close() error {
	if utils.IsNull(service) || utils.IsNull(service.provider) {
		return coreerrors.NewError(errorcode.MessagingProviderUnavailable)
	}
	return service.provider.Close()
}
