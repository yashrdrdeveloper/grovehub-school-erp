package helpers

import (
	"encoding/base64"
	"mime"
	"net/mail"
	"strings"

	maildto "grovehub/services/integration/internal/app/adapters/mail/dto"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"grovehub/services/integration/internal/app/validators/connection/constants"
)

func ValidateMailSend(value maildto.Send) error {
	for _, addresses := range [][]string{value.To, value.Cc, value.Bcc, value.ReplyTo} {
		if err := validateMailAddresses(addresses); err != nil {
			return err
		}
	}
	if len(value.To)+len(value.Cc)+len(value.Bcc) == 0 ||
		strings.TrimSpace(value.Subject) == "" || len(value.Subject) > 998 || strings.ContainsAny(value.Subject, "\r\n") ||
		(value.Body.Text == "" && value.Body.HTML == "") || len(value.Body.Text)+len(value.Body.HTML) > 2<<20 ||
		len(value.Attachments) > 20 {
		return errorconstants.ErrInvalidMail
	}

	size := 0
	for _, attachment := range value.Attachments {
		if attachment.Filename == "" || len(attachment.Filename) > 255 || strings.ContainsAny(attachment.Filename, "\r\n") ||
			strings.ContainsAny(attachment.ContentType, "\r\n") || attachment.ContentType == "" ||
			strings.ContainsAny(attachment.ContentID, "\r\n") {
			return errorconstants.ErrInvalidMail
		}
		if _, _, err := mime.ParseMediaType(attachment.ContentType); err != nil {
			return errorconstants.ErrInvalidMail
		}
		data, err := base64.StdEncoding.DecodeString(attachment.ContentBase64)
		if err != nil || len(data) == 0 {
			return errorconstants.ErrInvalidMail
		}
		size += len(data)
		if size > constants.MaxAttachmentBytes {
			return errorconstants.ErrInvalidMail
		}
	}
	return nil
}

func validateMailAddresses(values []string) error {
	if len(values) > 100 {
		return errorconstants.ErrInvalidMail
	}
	for _, address := range values {
		if len(address) > 320 || strings.ContainsAny(address, "\r\n") {
			return errorconstants.ErrInvalidMail
		}
		parsed, err := mail.ParseAddress(address)
		if err != nil || parsed.Address != address {
			return errorconstants.ErrInvalidMail
		}
	}
	return nil
}
