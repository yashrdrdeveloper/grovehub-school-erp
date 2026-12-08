package entity

import "grovehub/services/foundation/internal/app/constants/domain"

// ContactIdentity is the comparable, normalized identity of a contact.
// Ownership and mutable contact attributes are deliberately excluded.
type ContactIdentity struct {
	Type            domain.ContactType
	NormalizedValue string
}

// Identity returns the normalized identity used by validation and mutation logic.
func (contact Contact) Identity() ContactIdentity {
	return ContactIdentity{Type: contact.Type, NormalizedValue: contact.NormalizedValue}
}
