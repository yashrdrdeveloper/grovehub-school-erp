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
	identity:=func(kind,topic,assetType string)catalog.Registration {
		return catalog.Registration{Type:kind,Topic:topic,Project:func(ctx context.Context,raw []byte)(entity.Activity,error){
			return projectIdentity(ctx,kind,assetType,raw)
		}}
	}
	return []catalog.Registration{
		{Type:events.ActivityOccurred,Topic:events.ActivityOccurredTopic,Project:func(_ context.Context,raw []byte)(entity.Activity,error){return projectOccurrence(raw)}},
		{Type:events.InvitationDelivery,Topic:events.InvitationDeliveryTopic,Project:projectInvitation},
		identity(events.AccountChanged,events.AccountChangedTopic,"ACCOUNT"),
		identity(events.AccountRegistrationChanged,events.AccountRegistrationChangedTopic,"ACCOUNT"),
		identity(events.AccountMetadataChanged,events.AccountMetadataChangedTopic,"ACCOUNT"),
		identity(events.AccountAuthorityChanged,events.AccountAuthorityChangedTopic,"ACCOUNT"),
		identity(events.RoleChanged,events.RoleChangedTopic,"ROLE"),
		identity(events.RoleMetadataChanged,events.RoleMetadataChangedTopic,"ROLE"),
		identity(events.ApprovalChanged,events.ApprovalChangedTopic,"APPROVAL"),
	}
}

// Built-in registrations are validated once at process initialization. Invalid
// developer-owned definitions are programming errors, never accepted silently.
var registered = func()*catalog.Catalog {
	value,err:=catalog.New(registrations()...)
	if err!=nil { panic(err) }
	return value
}()

func Catalog()*catalog.Catalog { return registered }

func Project(ctx context.Context,kind string,raw []byte)(entity.Activity,error) {
	return registered.Project(ctx,kind,raw)
}
