package main

func checkerSelfTestArchitectureCheckerSelfTestDidNotRejectTheRelocatedIdentityPoliciesFixture() []string {
	var violations []string
	if !negativePolicyFixtureRejected() {
		violations = append(violations, "architecture checker self-test did not reject the relocated identityPolicies fixture")
	}
	return violations
}
