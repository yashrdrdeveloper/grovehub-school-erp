package replay

type Result struct {
	EventID   string `json:"eventId"`
	AuditID   string `json:"auditId"`
	Operation string `json:"operation"`
	Applied   bool   `json:"applied"`
	ReplayID  string `json:"replayId,omitempty"`
}
