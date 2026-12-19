package constants

const (
	ActivitySearchCapability       = "audit.search"
	ProjectActivityWriteCapability = "audit.project-activity.write"
	ProjectActivityReadCapability  = "audit.project-activity.read"
	MutationReceiptWriteCapability = "audit.receipt.write"
	MutationReceiptReadCapability  = "audit.receipt.read"
	TargetScopeProject             = "PROJECT"
	TargetScopeTenant              = "TENANT"
	ActivitySearchPath             = "/audit/restricted/search"
	ProjectActivitiesPath          = "/audit/restricted/projects/%s/activities"
	ProjectActivitySearchPath      = "/audit/restricted/projects/%s/activities/search"
	MutationReceiptsPath           = "/audit/restricted/projects/%s/tenants/%s/mutation-receipts"
	MutationReceiptPath            = "/audit/restricted/projects/%s/tenants/%s/mutation-receipts/%s"
	MutationReceiptSearchPath      = "/audit/restricted/projects/%s/tenants/%s/mutation-receipts/search"
)
