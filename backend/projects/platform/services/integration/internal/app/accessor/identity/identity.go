// Package identity defines Integration's generic session verification port.
package identity

import "grovehub/libs/platform/session"

type Accessor interface {
	AccessVerifier() session.AccessVerifier
}
