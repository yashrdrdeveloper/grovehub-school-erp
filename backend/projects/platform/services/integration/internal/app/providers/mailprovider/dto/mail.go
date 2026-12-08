package dto

// Send is provider-independent. The authenticated connection selects the sender.
// contentBase64 is standard RFC 4648 base64, not a provider-specific encoding.
type Send struct {
	To          []string     `json:"to"`
	Cc          []string     `json:"cc,omitempty"`
	Bcc         []string     `json:"bcc,omitempty"`
	ReplyTo     []string     `json:"replyTo,omitempty"`
	Subject     string       `json:"subject"`
	Body        Body         `json:"body"`
	Attachments []Attachment `json:"attachments,omitempty"`
}

type Body struct {
	Text string `json:"text,omitempty"`
	HTML string `json:"html,omitempty"`
}

type Attachment struct {
	Filename      string `json:"filename"`
	ContentType   string `json:"contentType"`
	ContentBase64 string `json:"contentBase64"`
	ContentID     string `json:"contentId,omitempty"`
	Inline        bool   `json:"inline,omitempty"`
}

type AttachmentData struct {
	AttachmentID  string `json:"attachmentId,omitempty"`
	Filename      string `json:"filename,omitempty"`
	ContentType   string `json:"contentType,omitempty"`
	Size          int64  `json:"size"`
	ContentBase64 string `json:"contentBase64"`
}

type Message struct {
	ID          string           `json:"id"`
	ThreadID    string           `json:"threadId,omitempty"`
	Subject     string           `json:"subject,omitempty"`
	From        string           `json:"from,omitempty"`
	To          []string         `json:"to,omitempty"`
	Cc          []string         `json:"cc,omitempty"`
	Bcc         []string         `json:"bcc,omitempty"`
	ReplyTo     []string         `json:"replyTo,omitempty"`
	Body        Body             `json:"body"`
	Snippet     string           `json:"snippet,omitempty"`
	ReceivedAt  string           `json:"receivedAt,omitempty"`
	SentAt      string           `json:"sentAt,omitempty"`
	Labels      []string         `json:"labels,omitempty"`
	Attachments []AttachmentData `json:"attachments,omitempty"`
}

type Page struct {
	Messages      []Message `json:"messages"`
	NextPageToken string    `json:"nextPageToken,omitempty"`
}
