package schema

type Repository interface {
	CheckActivity() error
	CheckRejection() error
	CheckReceipt() error
	CheckProjectActivity() error
	CheckMutationReceipt() error
}
