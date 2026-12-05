package rbacprovision

import (
	"context"
	"errors"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

var ErrInvalid = errors.New("invalid initial tenant RBAC manifest")
var ErrConflict = errors.New("tenant RBAC already initialized or account version changed")

type Administrator struct {
	AccountID string `json:"accountId"`
	Version   int64  `json:"version"`
}

type Manifest struct {
	TenantID       string            `json:"tenantId"`
	Administrators []Administrator   `json:"administrators"`
	Permissions    []authconstants.PermissionCode `json:"permissions"`
}

type Result struct {
	ReceiptID      string `json:"receiptId"`
	RoleID         string `json:"roleId"`
	Administrators int    `json:"administrators"`
	Permissions    int    `json:"permissions"`
}

type Repository interface {
	Apply(context.Context, Manifest, string, string) (Result, error)
}
