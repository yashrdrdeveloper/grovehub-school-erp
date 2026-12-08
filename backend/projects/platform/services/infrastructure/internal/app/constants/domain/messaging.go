package domain

type MessagingStatus string

const (
	MessagingPending MessagingStatus = "PENDING"
	MessagingSending MessagingStatus = "SENDING"
	MessagingSent    MessagingStatus = "SENT"
)
