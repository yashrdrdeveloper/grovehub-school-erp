package errorcode

import stderrors "errors"

var ErrInvalidMail = stderrors.New("invalid mail input")
