package constants

const (
	MaxPageSize           = 500
	ConnectionTable       = "integration.connections AS c"
	ConnectionColumns     = "c.*"
	SubscriptionJoin      = "JOIN integration.webhook_subscriptions AS w ON w.connection_id=c.id"
	ExpiringActive        = "c.provider=? AND c.status=? AND w.resource=? AND w.status=? AND w.expires_at<?"
	AfterConnection       = "c.id > ?"
	ConnectionOrder       = "c.id"
	ActiveGmailConnection = "id = ? AND provider = ? AND status = ?"
	LockUpdate            = "UPDATE"
)
