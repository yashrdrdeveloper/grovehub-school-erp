package invitation

// Content is the encrypted rendering input used by the invitation delivery worker.
type Content struct {
	Title       string
	Name        string
	Description string
	Button      string
	URL         string
	Minutes     int
}
