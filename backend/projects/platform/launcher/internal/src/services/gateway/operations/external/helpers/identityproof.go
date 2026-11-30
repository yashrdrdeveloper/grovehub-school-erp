package helpers

import (
	"net/http"
	"strings"

	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
)

// Never interpret forwarded proofs before verifying the workload and exact
// route capability. Legacy callers remain until the coordinated Registry cutover.
func AdaptIdentityProof(r *http.Request) bool {
	cookie, prefix, required := policies.IdentityProofFormat(r.Pattern)
	if !required {
		return true
	}

	if execution, ok := scope.From(r.Context()); ok {
		capability, level, found := policies.IdentityRegistryPolicy(r.Pattern)
		if !found || level != scope.Project || scope.ValidateExecution(execution) != nil ||
			execution.Target.Level != scope.Project || execution.PrincipalType != scope.Workload ||
			execution.CallerProjectID != execution.Target.ProjectID || execution.Capability != capability {
			return false
		}
	} else {
		claims, ok := core.WorkloadFrom(r.Context())
		if !ok || claims.Subject != "school" {
			return false
		}
	}

	values := r.Header.Values("X-GH-Identity-Proof")
	if len(values) != 1 || len(values[0]) == 0 || len(values[0]) > 2048 || strings.ContainsAny(values[0], " \t\r\n,;") {
		return false
	}

	proof := values[0]
	r.Header.Del("X-GH-Identity-Proof")
	r.Header.Del("Cookie")
	r.Header.Del("Authorization")
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: cookie, Value: proof})
	} else {
		r.Header.Set("Authorization", prefix+" "+proof)
	}

	return true
}
