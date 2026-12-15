package helpers

import (
	"fmt"
	"go/ast"
	"strconv"
	"strings"
)

type platformPolicy struct {
	access, exposure                                                                                        string
	capability, targetScope                                                                                 string
	targetProjectSource, targetTenantSource                                                                 string
	identityProofTarget                                                                                     string
	requireActor, requireAuthorization, requireWorkload, requireProvider, requireIdentityProof, requireCSRF bool
}

func validateMethodPolicy(policy platformPolicy, access string) error {
	if policy.requireActor && access == "public" {
		return fmt.Errorf("public routes cannot require an actor")
	}
	if policy.requireWorkload && access == "protected" {
		return fmt.Errorf("protected routes cannot combine session and workload authentication")
	}
	if policy.requireProvider && !policy.requireWorkload {
		return fmt.Errorf("provider authentication requires workload verification")
	}
	if policy.requireProvider && (policy.capability != "" || policy.targetScope != "" || policy.requireActor || policy.requireAuthorization) {
		return fmt.Errorf("provider authentication cannot be combined with Registry capability authorization")
	}
	if policy.requireAuthorization && (access != "protected" || !policy.requireActor || policy.capability == "") {
		return fmt.Errorf("authorization requires a protected actor route with a capability")
	}
	return nil
}

func platformRoutePolicy(doc *ast.CommentGroup, interfaceTarget bool) (platformPolicy, bool, error) {
	var result platformPolicy
	found := false
	if doc == nil {
		return result, false, nil
	}
	seen := map[string]bool{}
	for _, comment := range doc.List {
		line := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
		name, value, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		switch name {
		case "@Access", "@Exposure", "@Capability", "@TargetScope", "@TargetProject", "@TargetTenant", "@RequireActor", "@RequireAuthorization", "@RequireWorkload", "@RequireProvider", "@IdentityProof", "@CSRF":
			found = true
			if seen[name] {
				return result, true, fmt.Errorf("duplicate %s directive", name)
			}
			seen[name] = true
			if interfaceTarget && name != "@Access" && name != "@Exposure" {
				return result, true, fmt.Errorf("%s is only valid on a controller method", name)
			}
			if !interfaceTarget && (name == "@Access" || name == "@Exposure") {
				return result, true, fmt.Errorf("%s is only valid on a controller interface", name)
			}
			switch name {
			case "@Access":
				if value != "PUBLIC" && value != "PROTECTED" && value != "RESTRICTED" {
					return result, true, fmt.Errorf("invalid access %q", value)
				}
				result.access = value
			case "@Exposure":
				if value != "EXTERNAL" && value != "INTERNAL" {
					return result, true, fmt.Errorf("invalid exposure %q", value)
				}
				result.exposure = value
			case "@Capability":
				if value == "" || strings.TrimSpace(value) != value {
					return result, true, fmt.Errorf("invalid capability %q", value)
				}
				result.capability = value
			case "@TargetScope":
				if value != "PLATFORM" && value != "PROJECT" && value != "TENANT" {
					return result, true, fmt.Errorf("invalid target scope %q", value)
				}
				result.targetScope = value
			case "@TargetProject":
				result.targetProjectSource = value
			case "@TargetTenant":
				result.targetTenantSource = value
			case "@IdentityProof":
				if value == "" || strings.TrimSpace(value) != value {
					return result, true, fmt.Errorf("invalid identity proof target %q", value)
				}
				result.identityProofTarget = value
				result.requireIdentityProof = true
			case "@RequireActor", "@RequireAuthorization", "@RequireWorkload", "@RequireProvider", "@CSRF":
				parsed, err := strconv.ParseBool(value)
				if err != nil {
					return result, true, fmt.Errorf("%s requires true or false", name)
				}
				switch name {
				case "@RequireActor":
					result.requireActor = parsed
				case "@RequireAuthorization":
					result.requireAuthorization = parsed
				case "@RequireWorkload":
					result.requireWorkload = parsed
				case "@RequireProvider":
					result.requireProvider = parsed
				case "@CSRF":
					result.requireCSRF = parsed
				}
			}
		}
	}
	if interfaceTarget && found && (result.access == "" || result.exposure == "") {
		return result, true, fmt.Errorf("@Access and @Exposure are required when Platform route policy is declared")
	}
	if !interfaceTarget && found && result.capability != "" && result.targetScope == "" {
		return result, true, fmt.Errorf("@Capability requires @TargetScope")
	}
	return result, found, nil
}
