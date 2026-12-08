package person

import coreannotation "grovehub/libs/core/annotation"

type ContactValue struct {
	// @NotBlank
	Value     string `json:"value" normalize:"trim" validate:"notblank"`
	IsPrimary bool   `json:"isPrimary"`
}

type Contacts struct {
	// @Valid
	Emails []ContactValue `json:"emails,omitempty" validate:"valid"`
	// @Valid
	Phones []ContactValue `json:"phones,omitempty" validate:"valid"`
}

// PersonNames groups the common string-valued names for create requests.
type PersonNames struct {
	// @NotBlank
	// @Size max=100
	FirstName string `json:"firstName" normalize:"trim" validate:"notblank,maxrunes=100"`
	// @Size max=100
	MiddleName string `json:"middleName,omitempty" normalize:"trim" validate:"maxrunes=100"`
	// @NotBlank
	// @Size max=100
	LastName string `json:"lastName" normalize:"trim" validate:"notblank,maxrunes=100"`
}

type CreatePerson struct {
	PersonNames
	// @Valid
	Contacts Contacts `json:"contacts,omitempty" validate:"valid"`
}

// ResolvePerson contains the person-owned matching inputs used by account
// registration. Foundation owns the matching and create-on-miss behavior.
type ResolvePerson struct {
	// @NotBlank
	// @Size max=254
	Email string `json:"email" validate:"notblank,maxrunes=254"`
	// @Valid
	Names PersonNames `json:"names" validate:"valid"`
	// @Size max=40
	PhoneNumber string `json:"phoneNumber,omitempty" normalize:"trim" validate:"maxrunes=40"`
}

// @PatchRequestDto
// UpdatePerson distinguishes absent, null, and supplied values.
// FirstName and LastName cannot be cleared; MiddleName and Contacts can.
type UpdatePerson struct {
	// @NonNull
	// @NotBlank
	// @Size max=100
	FirstName coreannotation.Patch[string] `json:"firstName" normalize:"trim" validate:"nonnull,notblank,maxrunes=100"`
	// @Size max=100
	MiddleName coreannotation.Patch[string] `json:"middleName" normalize:"trim" validate:"maxrunes=100"`
	// @NonNull
	// @NotBlank
	// @Size max=100
	LastName coreannotation.Patch[string] `json:"lastName" normalize:"trim" validate:"nonnull,notblank,maxrunes=100"`
	// @Valid
	Contacts coreannotation.Patch[Contacts] `json:"contacts" validate:"valid"`
}
