package constants

import "errors"

var ErrTransactionRequired = errors.New("audit producer requires a transactional outbox")
