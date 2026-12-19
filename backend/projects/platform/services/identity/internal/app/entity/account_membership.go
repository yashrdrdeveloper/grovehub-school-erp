package entity

import "time"

// @Entity identity.account_memberships
type AccountMembership struct {
	AccountID string    `gorm:"column:account_id;primaryKey;type:uuid;not null" json:"accountId"`
	TenantID  string    `gorm:"column:tenant_id;primaryKey;type:text;not null" json:"tenantId"`
	Status    string    `gorm:"column:status;type:text;not null" json:"status"`
	Version   int64     `gorm:"column:version;type:bigint;not null" json:"version"`
	CreatedAt time.Time `gorm:"column:created_at;not null" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null" json:"updatedAt"`
}
