// Package producer owns the event payloads published through Audit.
package producer

// Event contains a versioned domain envelope. Audit validates the schema and
// owns subject selection and transactional outbox publication.
type Event struct {
	Type    string
	Payload []byte
}
