package audit

import "time"

type InvitationDetails struct {
	AccountID     string     `json:"accountId"`
	Purpose       string     `json:"purpose"`
	Operation     string     `json:"operation"`
	Attempt       int        `json:"attempt"`
	Reason        string     `json:"reason,omitempty"`
	NextAttemptAt *time.Time `json:"nextAttemptAt,omitempty"`
}

type SnapshotDetails struct {
	Old         *Snapshot `json:"old"`
	New         *Snapshot `json:"new"`
	RequestID   *string   `json:"requestId,omitempty"`
	RequestType string    `json:"requestType,omitempty"`
}
