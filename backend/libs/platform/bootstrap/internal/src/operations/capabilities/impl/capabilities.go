package impl

import (
	"fmt"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/bootstrap/internal/src/contracts"
	"sort"
)

// CollectCapabilities derives the capability catalog from owning-service
// route metadata. It does not register capabilities or grant workloads.
func Collect(runtimes []contracts.Runtime) ([]contracts.CapabilityDefinition, error) {
	byCode := make(map[string]string)
	for _, runtime := range runtimes {
		if utils.IsNull(runtime) {
			return nil, fmt.Errorf("cannot collect capabilities from a nil runtime")
		}
		for _, route := range runtime.Routes() {
			if route.Policy.Capability == "" {
				continue
			}
			code, target := route.Policy.Capability, route.Policy.TargetScope
			if code == "" || target == "" || (target != "PLATFORM" && target != "PROJECT" && target != "TENANT") {
				return nil, fmt.Errorf("invalid capability metadata on %s %s", route.Method, route.Pattern)
			}
			if previous, exists := byCode[code]; exists && previous != target {
				return nil, fmt.Errorf("capability %q has conflicting scopes %s and %s", code, previous, target)
			}
			byCode[code] = target
		}
	}
	result := make([]contracts.CapabilityDefinition, 0, len(byCode))
	for code, target := range byCode {
		result = append(result, contracts.CapabilityDefinition{Code: code, Scope: target})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Code < result[j].Code })
	return result, nil
}
