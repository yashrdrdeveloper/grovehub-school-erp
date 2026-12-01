package mappers

import (
	"grovehub/services/identity/internal/app/entity"
	changed "grovehub/services/identity/internal/app/events/producers/account/operations/changed"
)

func Snapshot(account *entity.Account) *changed.Snapshot {
	if account == nil {
		return nil
	}
	tenantID := ""
	if account.TenantID != nil {
		tenantID = *account.TenantID
	}
	return &changed.Snapshot{
		AccountID: account.AccountID,
		PersonGID: account.PersonGID,
		TenantID:  tenantID,
		Username:  account.Username,
		Status:    string(account.Status),
		Version:   account.Version,
	}
}
