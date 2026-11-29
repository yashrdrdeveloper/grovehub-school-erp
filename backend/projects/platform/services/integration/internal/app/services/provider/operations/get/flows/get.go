package flows

import providerdto "grovehub/services/integration/internal/app/providers/dto"

type Get struct {
	ID         string
	Descriptor providerdto.Descriptor
}
