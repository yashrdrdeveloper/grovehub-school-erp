package errorcode

import stderrors "errors"

var ErrInvalidMail = stderrors.New("invalid mail input")

var ErrIntegrationEventStoreRequired = stderrors.New(IntegrationEventStoreIsRequiredMessage)
