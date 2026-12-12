package helpers

import (
	"encoding/base64"
	"mime"
	"net/mail"
	"strings"

	errors "grovehub/services/integration/internal/app/constants/error"
	dto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
	"grovehub/services/integration/internal/app/providers/mailprovider/validators/send/constants"
)

func checkAddresses(values []string) error {
	if len(values) > 100 {
		return errors.ErrInvalidMail
	}
	for _, address := range values {
		if len(address) > 320 || strings.ContainsAny(address, "\r\n") {
			return errors.ErrInvalidMail
		}
		parsed, err := mail.ParseAddress(address)
		if err != nil || parsed.Address != address {
			return errors.ErrInvalidMail
		}
	}
	return nil
}

func ValidateSend(value dto.Send) error {
	for _, addresses := range [][]string{value.To, value.Cc, value.Bcc, value.ReplyTo} {
		if err := checkAddresses(addresses); err != nil {
			return err
		}
	}
	if len(value.To)+len(value.Cc)+len(value.Bcc) == 0 {
		return errors.ErrInvalidMail
	}
	if strings.TrimSpace(value.Subject) == "" || len(value.Subject) > 998 || strings.ContainsAny(value.Subject, "\r\n") {
		return errors.ErrInvalidMail
	}
	if value.Body.Text == "" && value.Body.HTML == "" {
		return errors.ErrInvalidMail
	}
	if len(value.Body.Text)+len(value.Body.HTML) > 2<<20 {
		return errors.ErrInvalidMail
	}
	if len(value.Attachments) > 20 {
		return errors.ErrInvalidMail
	}
	size := 0
	for _, attachment := range value.Attachments {
		if attachment.Filename == "" || len(attachment.Filename) > 255 || strings.ContainsAny(attachment.Filename, "\r\n") ||
			strings.ContainsAny(attachment.ContentType, "\r\n") || attachment.ContentType == "" ||
			strings.ContainsAny(attachment.ContentID, "\r\n") {
			return errors.ErrInvalidMail
		}
		if _, _, err := mime.ParseMediaType(attachment.ContentType); err != nil {
			return errors.ErrInvalidMail
		}
		data, err := base64.StdEncoding.DecodeString(attachment.ContentBase64)
		if err != nil || len(data) == 0 {
			return errors.ErrInvalidMail
		}
		size += len(data)
		if size > constants.MaxAttachmentBytes {
			return errors.ErrInvalidMail
		}
	}
	return nil
}
