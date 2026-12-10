package impl

import (
	"context"
	"crypto/ed25519"
	coregateway "grovehub/libs/core/gateway"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/platform/scope"
	"grovehub/services/registry/internal/app/services/authorization/helpers"
	"grovehub/services/registry/internal/app/services/authorization/operations/verify/flows"
	"grovehub/services/registry/internal/app/services/authorization/operations/verify/strategies"
	"grovehub/services/registry/internal/app/services/authorization/readmodel"
	validationhelpers "grovehub/services/registry/internal/app/validators/workload/helpers"
	"time"
)

// @Strategy
type Verifier struct {
	readmodel readmodel.Reader
	audience  string
}

var _ strategies.VerifyStrategy = (*Verifier)(nil)

func New(model readmodel.Reader, audience string) strategies.VerifyStrategy {
	return &Verifier{readmodel: model, audience: audience}
}

func (strategy *Verifier) Validate(ctx context.Context, state *flows.Verify) corepipeline.Outcome[context.Context] {
	r := state.Request
	if ctx == nil || ctx.Err() != nil || strategy.audience == "" || strategy.readmodel == nil || scope.ValidateTarget(r.Target) != nil || validationhelpers.ValidateIdentifier(r.Capability) != nil || r.Method == "" || r.RequestURI == "" || (r.Target.ProjectID != "" && validationhelpers.ValidateID(r.Target.ProjectID) != nil) || (r.Target.TenantID != "" && validationhelpers.ValidateID(r.Target.TenantID) != nil) {
		return corepipeline.Fail[context.Context](scope.ErrDenied)
	}
	keyID, ok := helpers.KeyID(r.Token)
	if !ok {
		return corepipeline.Fail[context.Context](scope.ErrDenied)
	}
	state.KeyID = keyID
	return corepipeline.Next[context.Context]()
}

func (strategy *Verifier) Resolve(ctx context.Context, state *flows.Verify) corepipeline.Outcome[context.Context] {
	r := state.Request
	value, err := strategy.readmodel.Resolve(ctx, state.KeyID, r.Target, r.Capability, r.AllowInactiveTarget)
	if err != nil || validationhelpers.ValidateID(value.WorkloadID) != nil || (value.CallerProjectID != "" && validationhelpers.ValidateID(value.CallerProjectID) != nil) || len(value.PublicKey) != ed25519.PublicKeySize || (r.RequireDelegation && (!value.AllowDelegation || r.Target.Level == scope.Platform)) {
		return corepipeline.Fail[context.Context](scope.ErrDenied)
	}
	state.Credential = value
	return corepipeline.Next[context.Context]()
}

func (strategy *Verifier) Verify(ctx context.Context, state *flows.Verify) corepipeline.Outcome[context.Context] {
	r, value := state.Request, state.Credential
	credentials := coregateway.Ed25519Credentials{Keys: map[string]coregateway.TrustedWorkloadKey{state.KeyID: {PublicKey: ed25519.PublicKey(value.PublicKey), Issuer: value.Issuer, Subject: value.Subject, Scopes: []string{r.Capability}}}}
	claims, err := credentials.VerifyCredential(ctx, r.Token)
	now := time.Now()
	if err != nil || claims.Audience != strategy.audience || len(claims.Scopes) != 1 || claims.Scopes[0] != r.Capability || claims.TargetScope != string(r.Target.Level) || claims.TargetProjectID != r.Target.ProjectID || claims.TargetTenantID != r.Target.TenantID || claims.RequestMethod != r.Method || claims.RequestURI != r.RequestURI || claims.TenantID != "" || claims.ActorGID != "" || claims.SessionID != "" || now.Before(value.ValidFrom) || !now.Before(value.ValidUntil) || claims.IssuedAt.Before(value.ValidFrom) || claims.IssuedAt.Before(value.WorkloadUpdatedAt) || value.GrantCreatedAt.IsZero() || claims.IssuedAt.Before(value.GrantCreatedAt) || claims.ExpiresAt.After(value.ValidUntil) {
		return corepipeline.Fail[context.Context](scope.ErrDenied)
	}
	return corepipeline.Next[context.Context]()
}

func (strategy *Verifier) Bind(ctx context.Context, state *flows.Verify) corepipeline.Outcome[context.Context] {
	value := state.Credential
	verified, err := scope.WithVerifiedExecution(ctx, scope.Execution{Target: state.Request.Target, Capability: state.Request.Capability, CallerProjectID: value.CallerProjectID, PrincipalType: scope.Workload, PrincipalID: value.WorkloadID, WorkloadID: value.WorkloadID})
	if err != nil {
		return corepipeline.Fail[context.Context](err)
	}
	return corepipeline.Return(verified, false)
}
