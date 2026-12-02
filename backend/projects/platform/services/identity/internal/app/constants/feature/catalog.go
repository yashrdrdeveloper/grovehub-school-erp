// Package feature owns the registered feature code vocabulary.
package feature

import "grovehub/libs/core/utils"

type Code string

const IdentityModule = "IDENTITY"

const (
	AccountManagement Code = "IDENTITY_ACCOUNT_MANAGEMENT"
	RoleManagement    Code = "IDENTITY_ROLE_MANAGEMENT"
	AuditManagement   Code = "IDENTITY_AUDIT_MANAGEMENT"
)

type Definition struct {
	Module string
	Code   Code
	Name   string
}

func Catalog() []Definition {
	return []Definition{
		{Code: AccountManagement, Name: "Account management", Module: IdentityModule},
		{Code: RoleManagement, Name: "Role management", Module: IdentityModule},
		{Code: AuditManagement, Name: "Audit management", Module: IdentityModule},
	}
}

func Find(code Code) (Definition, bool) {
	for _, item := range Catalog() {
		if utils.IsEqual(item.Code, code) {
			return item, true
		}
	}
	return Definition{}, false
}

func Known(code Code) bool {
	_, known := Find(code)
	return known
}
