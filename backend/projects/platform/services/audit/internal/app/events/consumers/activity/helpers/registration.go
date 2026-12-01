package helpers

import (
	"context"

	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/events/catalog"
	validatorimpl "grovehub/services/audit/internal/app/validators/events/impl"
)

var eventValidator = validatorimpl.New()

func registrations() []catalog.Registration {
	versioned := func(kind, topic string) catalog.Registration {
		return catalog.Registration{
			Type: kind,
			Topic: topic,
			Project: func(_ context.Context, raw []byte) (entity.Activity, error) {
				return projectVersioned(kind, raw)
			},
		}
	}
	return []catalog.Registration{
		{
			Type: events.ActivityOccurred,
			Topic: events.ActivityOccurredTopic,
			Project: func(_ context.Context, raw []byte) (entity.Activity, error) {
				return projectOccurrence(raw)
			},
		},
		versioned(events.InvitationDelivery, events.InvitationDeliveryTopic),
		versioned(events.AccountChanged, events.AccountChangedTopic),
		versioned(events.AccountRegistrationChanged, events.AccountRegistrationChangedTopic),
		versioned(events.AccountMetadataChanged, events.AccountMetadataChangedTopic),
		versioned(events.AccountAuthorityChanged, events.AccountAuthorityChangedTopic),
		versioned(events.RoleChanged, events.RoleChangedTopic),
		versioned(events.RoleMetadataChanged, events.RoleMetadataChangedTopic),
		versioned(events.ApprovalChanged, events.ApprovalChangedTopic),
	}
}

var registered = func() *catalog.Catalog {
	value, err := catalog.New(registrations()...)
	if err != nil {
		panic(err)
	}
	return value
}()

func Catalog() *catalog.Catalog { return registered }

func Project(ctx context.Context, kind string, raw []byte) (entity.Activity, error) {
	return registered.Project(ctx, kind, raw)
}
