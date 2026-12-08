package entity

import (
	"encoding/json"
	"time"

	"grovehub/services/identity/internal/app/constants/domain"
)

// @Entity identity.accounts
type Account struct {
	AccountID                  string               `gorm:"column:account_id;primaryKey;type:uuid;not null" json:"accountId"`
	PersonGID                  string               `gorm:"column:person_gid;type:uuid;not null" json:"personGid"`
	TenantID                   *string              `gorm:"column:tenant_id;type:text" json:"-"`
	PrimaryRoleID              *string              `gorm:"column:primary_role_id;->;-:migration" json:"primaryRoleId"`
	SecondaryRoleIDs           json.RawMessage      `gorm:"column:secondary_role_ids;type:jsonb;->;-:migration" json:"secondaryRoleIds"`
	Username                   *string              `gorm:"column:username;type:text" json:"username"`
	Email                      string               `gorm:"column:email;type:text;not null" json:"email"`
	Phone                      *string              `gorm:"column:phone;type:text" json:"-"`
	Status                     domain.AccountStatus `gorm:"column:status;type:text;not null" json:"status"`
	Version                    int64                `gorm:"column:version;type:bigint;not null" json:"version"`
	SearchDetails              string               `gorm:"column:search_details;type:text;not null" json:"-"`
	RegistrationIdempotencyKey *string              `gorm:"column:registration_idempotency_key;type:text" json:"-"`
	RegistrationRequestHash    *string              `gorm:"column:registration_request_hash;type:text" json:"-"`
	CreatedAt                  time.Time            `gorm:"column:created_at;not null" json:"createdAt"`
	UpdatedAt                  time.Time            `gorm:"column:updated_at;not null" json:"updatedAt"`
}
