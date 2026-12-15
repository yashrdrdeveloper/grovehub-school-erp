package connection

import (
	coreannotation "grovehub/libs/core/annotation"
	providerdto "grovehub/services/integration/internal/app/adapters/dto"
	maildto "grovehub/services/integration/internal/app/adapters/mail/dto"
	dto "grovehub/services/integration/internal/app/dto/connection"
)

// PairInput combines trusted tenant scope with a resource identifier at the
// Integration service boundary.
type PairInput struct {
	TenantID   string
	ResourceID string
}

type CreateInput struct {
	TenantID string
	Request  dto.CreateConnection
}

type OAuthFinishInput struct {
	Provider string
	Code     string
	State    string
}

type TestInput struct {
	TenantID   string
	ResourceID string
	Direction  string
}

type ActionInput struct {
	TenantID   string
	ResourceID string
	Action     providerdto.Action
}

// ConnectionValidator validates immutable request IDs and creation input.
type ConnectionValidator interface {
	CreateRules() coreannotation.ValidationRules[CreateInput]
	PairRules() coreannotation.ValidationRules[PairInput]
	BeginOAuthRules() coreannotation.ValidationRules[PairInput]
	FinishOAuthRules() coreannotation.ValidationRules[OAuthFinishInput]
	TestRules() coreannotation.ValidationRules[TestInput]
	WatchRules() coreannotation.ValidationRules[PairInput]
	ListTestsRules() coreannotation.ValidationRules[PairInput]
	ActionRules() coreannotation.ValidationRules[ActionInput]
	MailSendRules() coreannotation.ValidationRules[maildto.Send]
}
