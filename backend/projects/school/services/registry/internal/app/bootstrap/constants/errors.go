package constants

import "errors"

var (
	ErrIntegrationClientRequired = errors.New("Registry bootstrap requires the School Integration Registry client")
	ErrProjectIDRequired         = errors.New("Registry bootstrap requires the School project ID")
	ErrWorkloadVerifierRequired  = errors.New("Registry bootstrap requires a workload verifier")
)
