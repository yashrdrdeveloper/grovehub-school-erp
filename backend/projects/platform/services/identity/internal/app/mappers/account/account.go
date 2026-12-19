package account

import (
	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/entity"
)

// @Mapper Mapper
type Mapper interface {
	// @Mapping AccountID=account.AccountID
	// @Mapping PersonGID=account.PersonGID
	// @Mapping Username=account.Username
	// @Mapping PrimaryRoleID=account.PrimaryRoleID
	// @Mapping SecondaryRoleIDs=secondaryRoles(account.SecondaryRoleIDs)
	// @Mapping Email=account.Email
	// @Mapping Status=string(account.Status)
	// @Mapping Version=account.Version
	// @Mapping CreatedAt=account.CreatedAt
	// @Mapping UpdatedAt=account.UpdatedAt
	// @Mapping Projects=emptyProjects()
	ToResponse(account entity.Account) accountdto.Account

	// Account event projection excludes credentials and preserves the existing tenant representation.
	// @Mapping AccountID=account.AccountID
	// @Mapping PersonGID=account.PersonGID
	// @Mapping TenantID=tenantID(account.TenantID)
	// @Mapping Username=account.Username
	// @Mapping Status=string(account.Status)
	// @Mapping Version=account.Version
	ToSnapshot(account entity.Account) accountdto.Snapshot

	// @Mapping AccountID=account.AccountID
	// @Mapping Username=account.Username
	// @Mapping Version=account.Version
	ToMetadataSnapshot(account entity.Account) accountdto.MetadataSnapshot
}
