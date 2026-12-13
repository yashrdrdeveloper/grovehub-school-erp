package account

// Snapshot excludes all credential material.
type Snapshot struct {
	AccountID string  `json:"accountId"`
	PersonGID string  `json:"personGid"`
	TenantID  string  `json:"tenantId"`
	Username  *string `json:"username,omitempty"`
	Status    string  `json:"status"`
	Version   int64   `json:"version"`
}

// @Event topic=identity_account_changed type=identity.account.changed.v1 source=identity
type Changed struct {
	Operation string    `json:"operation"`
	Old       *Snapshot `json:"old,omitempty"`
	New       *Snapshot `json:"new,omitempty"`
}

type MetadataSnapshot struct {
	AccountID string  `json:"accountId"`
	Username  *string `json:"username"`
	Version   int64   `json:"version"`
}

type MetadataChanged struct {
	TenantID  string           `json:"tenantId"`
	ActorID   string           `json:"actorId"`
	Operation string           `json:"operation"`
	Old       MetadataSnapshot `json:"old"`
	New       MetadataSnapshot `json:"new"`
}
