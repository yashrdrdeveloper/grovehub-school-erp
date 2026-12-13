package events

import internal "grovehub/services/foundation/internal/app/dto/person"

type ChangedEvent = internal.Changed

const (
	ChangedEventType = internal.ChangedType
	ChangedTopic     = internal.ChangedTopic
)
