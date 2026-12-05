package register

import "errors"

var (
	ErrAmbiguousPerson = errors.New("ambiguous person")
	ErrContactMismatch = errors.New("Foundation contact mismatch")
)
