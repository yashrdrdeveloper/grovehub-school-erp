package authorization

type FeatureCode string

const IdentityModule = "IDENTITY"

const (
	AccountManagement FeatureCode = "IDENTITY_ACCOUNT_MANAGEMENT"
	RoleManagement    FeatureCode = "IDENTITY_ROLE_MANAGEMENT"
	AuditManagement   FeatureCode = "IDENTITY_AUDIT_MANAGEMENT"
)

type FeatureDefinition struct {
	Module string
	Code   FeatureCode
	Name   string
}
