package constants

const (
	ServiceName           = "identity"
	BootstrapAdminCommand = "identity-bootstrap-admin"
	MailReconcileCommand  = "identity-mail-reconcile"
	RBACProvisionCommand  = "identity-rbac-provision"
)

const (
	DependenciesRequired        = "identity requires PostgreSQL, Foundation, Integration, and Infrastructure"
	EncryptionKeyRequired       = "identity invitation encryption key must be configured"
	TrustedSetupRequired        = "approval execution requires a trusted HTTPS setup URL"
	DatabaseRequired            = "identity migration requires a database"
	MigrationDatabaseError      = "identity migration DB: %w"
	DelegatedSessionUnavailable = "delegated session unavailable"
)
