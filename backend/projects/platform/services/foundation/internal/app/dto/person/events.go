package person

import foundationevents "grovehub/services/foundation/internal/app/constants/events"

// Changed is the versioned public Person event payload. Contact fields are
// intentionally part of the existing Person snapshot contract; consumers must
// treat snapshots as sensitive and never log them.
// @Event topic=foundation_person_changed type=foundation.person.changed.v1 source=foundation typeConst=ChangedType
type Changed struct {
	Operation foundationevents.Operation `json:"operation"`
	Old       *Person                    `json:"old"`
	New       *Person                    `json:"new"`
}
