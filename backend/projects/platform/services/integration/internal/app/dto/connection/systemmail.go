package connection

// SystemMailRequest is Integration's typed provider-neutral mail capability.
type SystemMailRequest struct {
	DeliveryID string   `json:"deliveryId"`
	Recipients []string `json:"to"`
	Subject    string   `json:"subject"`
	HTMLBody   string   `json:"htmlBody"`
	TextBody   string   `json:"textBody"`
}

type SystemMailReceipt struct {
	Accepted bool `json:"accepted"`
}
