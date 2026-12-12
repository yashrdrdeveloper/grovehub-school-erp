package connection

type CreateConnection struct {
	Provider string `json:"provider"`
	OwnerGID string `json:"ownerGid"`
}

type ConfigureSystemMailSender struct {
	ConnectionID string `json:"connectionId" normalize:"trim,uuidv7" validate:"uuidv7"`
}

// SystemMailRequest is Integration's typed provider-neutral mail capability.
type SystemMailRequest struct {
	DeliveryID string   `json:"deliveryId"`
	Recipients []string `json:"to"`
	Subject    string   `json:"subject"`
	HTMLBody   string   `json:"htmlBody"`
	TextBody   string   `json:"textBody"`
}
