package constants

import "errors"

var (
	ErrWorkloadVerifierRequired = errors.New("Integration bootstrap requires a workload verifier")
)
