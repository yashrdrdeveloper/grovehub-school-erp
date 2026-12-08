package domain

type AccountStatus string

const (
	PendingSetup AccountStatus = "PENDING_SETUP"
	Active       AccountStatus = "ACTIVE"
	Suspended    AccountStatus = "SUSPENDED"
	Deactivated  AccountStatus = "DEACTIVATED"
)
