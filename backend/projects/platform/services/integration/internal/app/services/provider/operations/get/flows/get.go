package flows

import providerdto "grovehub/services/integration/internal/app/adapters/dto"

type Get struct {
	ID         string
	Descriptor providerdto.Descriptor
}
