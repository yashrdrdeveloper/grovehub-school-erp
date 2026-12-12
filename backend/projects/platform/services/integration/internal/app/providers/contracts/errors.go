package contracts

// Error is a safe normalized provider outcome. It never contains upstream
// bodies, authorization headers or tokens.
type Error struct {
	Code       string
	HTTPStatus int
	Retryable  bool
}

func (e *Error) Error() string { return "provider operation failed: " + e.Code }
