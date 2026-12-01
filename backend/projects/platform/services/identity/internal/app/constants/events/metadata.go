package events

const (
	AccountChangedTopic          = "identity_account_changed"
	AccountMetadataChangedTopic  = "identity_account_metadata_changed"
	RegistrationChangedTopic     = "identity_account_registration_changed"
	ApprovalChangedTopic         = "identity_approval_changed"
	RoleChangedTopic             = "identity_role_changed"
	RoleMetadataChangedTopic     = "identity_role_metadata_changed"
	AccountAuthorityChangedTopic = "identity_account_authority_changed"
	Created                      = "CREATED"
	Updated                      = "UPDATED"
	MetadataEventID              = "event-id"
	MetadataEventType            = "event-type"
	MetadataSource               = "source"
	MetadataScopeLevel           = "scope-level"
	MetadataProjectID            = "project-id"
	MetadataTenantID             = "tenant-id"
)
