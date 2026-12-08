package constants

import "time"

const ConsumerGroupPattern = `^[a-z][a-z0-9-]{0,31}$`
const BrokerHealthTimeout = 2 * time.Second
