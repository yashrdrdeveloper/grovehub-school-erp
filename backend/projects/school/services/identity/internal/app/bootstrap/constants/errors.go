package constants

import "errors"

var (
	ErrIntegrationClientRequired = errors.New("Identity bootstrap requires the School Integration Identity client")
	ErrWorkloadVerifierRequired  = errors.New("Identity bootstrap requires a workload verifier")
)
