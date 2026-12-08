package changed

import (
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
)

type Snapshot struct {
	AccountID string                        `json:"accountId"`
	PersonGID string                        `json:"personGid"`
	Status    domainconstants.AccountStatus `json:"status"`
	Version   int64                         `json:"version"`
}

type Changed struct {
	TenantID  string    `json:"tenantId"`
	ActorID   string    `json:"actorId"`
	Operation string    `json:"operation"`
	Old       *Snapshot `json:"old"`
	New       Snapshot  `json:"new"`
}
