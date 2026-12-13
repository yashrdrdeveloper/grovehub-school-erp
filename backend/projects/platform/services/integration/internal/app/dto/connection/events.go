package connection

import coreevents "grovehub/libs/core/events"

// MailboxChanged is a provider notification hint. Communication owns the
// message state and authoritative synchronization cursor.
// @Event topic=integration_mailbox_changed type=integration.mailbox.changed.v1 typeConst=ChangedEventType
type MailboxChanged struct {
	Provider     string `json:"provider"`
	ConnectionID string `json:"connectionId"`
	TenantID     string `json:"tenantId"`
	OwnerGID     string `json:"ownerGid"`
	Mailbox      string `json:"mailbox"`
	HistoryHint  string `json:"historyHint"`
}

type MailboxChangedEnvelope = coreevents.Envelope[MailboxChanged]
