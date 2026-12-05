package events

const (
	Source                    = "identity"
	AssetAccount              = "ACCOUNT"
	AssetRole                 = "ROLE"
	AssetApproval             = "APPROVAL"
	AssetInvitation           = "INVITATION"
	AccountChanged            = "identity.account.changed.v1"
	RegistrationChanged       = "identity.account.registration.changed.v1"
	AccountMetadataChanged    = "identity.account.metadata.changed.v1"
	AccountAuthorityChanged   = "identity.account.authority.changed.v1"
	RoleChanged               = "identity.role.changed.v1"
	RoleMetadataChanged       = "identity.role.metadata.changed.v1"
	ApprovalChanged           = "identity.approval.changed.v1"
	InvitationDeliveryChanged = "identity.invitation.delivery.changed.v1"
)
