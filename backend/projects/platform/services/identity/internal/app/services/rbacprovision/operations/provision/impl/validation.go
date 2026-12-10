package impl

import (
	"encoding/hex"
	"math"
	"strings"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	"grovehub/services/identity/internal/app/services/rbacprovision"
)

func canonical(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && utils.IsNotEqual(id, uuid.Nil) && utils.IsEqual(id.String(), value)
}

func validate(m rbacprovision.Manifest, operator, digest string) error {
	_, err := hex.DecodeString(digest)
	if err != nil || utils.IsNotEqual(len(digest), 64) || utils.IsNotEqual(digest, strings.ToLower(digest)) ||
		!canonical(operator) || !canonical(m.TenantID) || len(m.Administrators) < 1 || len(m.Administrators) > 3 ||
		len(m.Permissions) < 1 || len(m.Permissions) > len(authhelpers.PermissionCatalog()) {
		return rbacprovision.ErrInvalid
	}
	accounts := make(map[string]bool)
	for _, account := range m.Administrators {
		if !canonical(account.AccountID) || accounts[account.AccountID] || account.Version < 1 || utils.IsEqual(account.Version, math.MaxInt64) {
			return rbacprovision.ErrInvalid
		}
		accounts[account.AccountID] = true
	}
	codes, valid := authhelpers.DelegationSet(m.Permissions)
	if !valid {
		return rbacprovision.ErrInvalid
	}
	for _, code := range m.Permissions {
		if !authhelpers.CanDelegateToTenant(code) {
			return rbacprovision.ErrInvalid
		}
	}
	for _, code := range authhelpers.AdministratorRecoveryCapabilities() {
		if !codes[code] {
			return rbacprovision.ErrInvalid
		}
	}
	return nil
}
