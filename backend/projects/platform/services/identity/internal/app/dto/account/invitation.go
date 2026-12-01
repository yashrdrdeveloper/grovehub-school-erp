package account

// ResendResult preserves the existing invitation response wire contract.
type ResendResult struct {
	AccountID        string `json:"accountId"`
	InvitationStatus string `json:"invitationStatus"`
}
