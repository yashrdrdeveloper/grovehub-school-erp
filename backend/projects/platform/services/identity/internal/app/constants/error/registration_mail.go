package errorcode

import "errors"

const MailServiceUnavailableMessage = "system mail service or tenant is unavailable"

var ErrMailServiceUnavailable = errors.New(MailServiceUnavailableMessage)
