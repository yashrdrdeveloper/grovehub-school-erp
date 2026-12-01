package constants

type SchemaCheckType string

const (
	ActivitySchema        SchemaCheckType = "activity"
	RejectionSchema       SchemaCheckType = "rejection"
	EventReceiptsSchema   SchemaCheckType = "event_receipts"
	ProjectActivitySchema SchemaCheckType = "project_activity"
	MutationReceiptSchema SchemaCheckType = "mutation_receipt"
)
