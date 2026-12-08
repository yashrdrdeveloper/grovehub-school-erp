package communication

import "time"

const (
	ReconciliationPath      = "/integrations/restricted/mail/reconciliation/search"
	SearchTimeout           = 10 * time.Second
	MaximumRequestBodyBytes = 4096
)
