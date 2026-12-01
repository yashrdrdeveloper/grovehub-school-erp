package replay

type Request struct {
	// @NotBlank
	ProjectID     string `validate:"notblank"`
	// @NotBlank
	TenantID      string `validate:"notblank"`
	// @NotBlank
	EventID       string `validate:"notblank"`
	OperatorLabel string
	Apply         bool
}
