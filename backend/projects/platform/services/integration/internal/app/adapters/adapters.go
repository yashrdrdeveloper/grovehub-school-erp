// Package adapters defines capability-neutral adapter discovery contracts.
package adapters

import dto "grovehub/services/integration/internal/app/adapters/dto"

// Provider is capability agnostic; concrete adapters own their action lists.
type Provider interface {
	Descriptor() dto.Descriptor
}
