package helpers

import (
	"grovehub/libs/core/utils"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"grovehub/services/identity/internal/app/entity"
)

func IsEligibleRecoveryAccount(account entity.Account, tenant string) bool {
	return utils.IsNotEmpty(tenant) && utils.IsNotNull(account.TenantID) &&
		utils.IsEqual(*account.TenantID, tenant) && utils.IsEqual(account.Status, domainconstants.Active) &&
		account.Version > 0
}
