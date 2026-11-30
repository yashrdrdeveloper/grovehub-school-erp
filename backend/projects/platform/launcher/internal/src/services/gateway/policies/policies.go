package policies

import core "grovehub/libs/core/gateway"

var (
	foundation  = foundationPolicies()
	integration = integrationPolicies()
	identity    = identityPolicies()
	registry    = build()
)

func build() map[string]core.RoutePolicy {
	result := make(map[string]core.RoutePolicy)
	for _, group := range []map[string]core.RoutePolicy{identity, integration, foundation, auditPolicies()} {
		for pattern, policy := range group {
			result[pattern] = policy
		}
	}

	return result
}

func Find(pattern string) (core.RoutePolicy, bool) {
	policy, ok := registry[pattern]
	return policy, ok
}

func Validate(pattern string, policy core.RoutePolicy) bool {
	expected, ok := Find(pattern)
	return ok && expected == policy
}

// IsFoundationRoute identifies a registered Foundation workload operation.
func IsFoundationRoute(pattern string) bool {
	_, ok := foundation[pattern]
	return ok
}

// IsIntegrationActorRoute identifies registered Integration operations whose
// resource controllers enforce actor ownership after live session verification.
func IsIntegrationActorRoute(pattern string) bool {
	_, ok := IntegrationActorPolicy(pattern)
	return ok
}

// IntegrationActorPolicy resolves the owning service's policy in one lookup.
func IntegrationActorPolicy(pattern string) (core.RoutePolicy, bool) {
	policy, ok := integration[pattern]
	return policy, ok && policy.RequireActor
}
