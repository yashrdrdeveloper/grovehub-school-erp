// Package delegation exposes the Platform workload-delegation operation.
package delegation

import "grovehub/libs/platform/gateway/workload/delegation/internal/src/impl"

type AuthorizeActor = impl.AuthorizeActor

var Verify = impl.Verify
var SingleSecret = impl.SingleSecret
