// Package helpers owns mail-specific RFC 5322 and MIME serialization.
package helpers

import (
	"bytes"
	"encoding/base64"
	"fmt"
	coreannotation "grovehub/libs/core/annotation"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"net/textproto"
	"strings"

	apperrors "grovehub/services/integration/internal/app/constants/error"
	mailconstants "grovehub/services/integration/internal/app/providers/mailprovider/constants"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
	mailvalidators "grovehub/services/integration/internal/app/providers/mailprovider/validators/send/impl"
)

func checkSender(sender string) error {
	parsed, err := mail.ParseAddress(sender)
	if err != nil || parsed.Address != sender || strings.ContainsAny(sender, "\r\n") {
		return apperrors.ErrInvalidMail
	}
	return nil
}

func encodeBodyPart(w *multipart.Writer, contentType, content string) error {
	header := make(textproto.MIMEHeader)
	header.Set(mailconstants.HeaderContentType, contentType+mailconstants.CharsetParameter+mailconstants.UTF8Charset)
	header.Set(mailconstants.HeaderContentTransferEncoding, mailconstants.Base64TransferEncoding)
	part, err := w.CreatePart(header)
	if err != nil {
		return err
	}
	return writeEncoded(part, []byte(content))
}

func writeEncoded(dst io.Writer, source []byte) error {
	// RFC 2045 base64 body lines have at most 76 characters, separated by CRLF.
	encoded := base64.StdEncoding.EncodeToString(source)
	for len(encoded) > mailconstants.MaximumEncodedLineLength {
		if _, err := io.WriteString(dst, encoded[:mailconstants.MaximumEncodedLineLength]+mailconstants.CRLF); err != nil {
			return err
		}
		encoded = encoded[mailconstants.MaximumEncodedLineLength:]
	}
	_, err := io.WriteString(dst, encoded+mailconstants.CRLF)
	return err
}

func mimeBody(s maildto.Send) (string, []byte, error) {
	if s.Body.Text != "" && s.Body.HTML != "" {
		var output bytes.Buffer
		writer := multipart.NewWriter(&output)
		if err := encodeBodyPart(writer, mailconstants.TextPlainMediaType, s.Body.Text); err != nil {
			return "", nil, err
		}
		if err := encodeBodyPart(writer, mailconstants.TextHTMLMediaType, s.Body.HTML); err != nil {
			return "", nil, err
		}
		if err := writer.Close(); err != nil {
			return "", nil, err
		}
		return mailconstants.MultipartAlternativeType + mailconstants.BoundaryParameter + writer.Boundary(), output.Bytes(), nil
	}
	content := s.Body.Text
	mediaType := mailconstants.TextPlainMediaType
	if s.Body.HTML != "" {
		content = s.Body.HTML
		mediaType = mailconstants.TextHTMLMediaType
	}
	return mediaType + mailconstants.CharsetParameter + mailconstants.UTF8Charset, []byte(content), nil
}

// BuildMIME serializes a structured mail request to RFC 5322/MIME bytes.
// Providers encode the resulting bytes according to their own API protocols.
func BuildMIME(sender string, s maildto.Send) ([]byte, error) {
	if _, err := coreannotation.Process(s, mailvalidators.NewMailSendValidator().SendRules()); err != nil {
		return nil, err
	}
	if err := checkSender(sender); err != nil {
		return nil, err
	}
	var message bytes.Buffer
	for _, h := range []struct{ name, value string }{
		{mailconstants.HeaderFrom, sender}, {mailconstants.HeaderTo, strings.Join(s.To, mailconstants.AddressListSeparator)}, {mailconstants.HeaderCC, strings.Join(s.Cc, mailconstants.AddressListSeparator)},
		{mailconstants.HeaderBCC, strings.Join(s.Bcc, mailconstants.AddressListSeparator)}, {mailconstants.HeaderReplyTo, strings.Join(s.ReplyTo, mailconstants.AddressListSeparator)},
	} {
		if h.value != "" {
			fmt.Fprintf(&message, mailconstants.HeaderLineFormat, h.name, h.value)
		}
	}
	fmt.Fprintf(&message, mailconstants.SubjectLineFormat, mime.QEncoding.Encode(mailconstants.UTF8Encoding, s.Subject))
	contentType, body, err := mimeBody(s)
	if err != nil {
		return nil, err
	}
	if len(s.Attachments) == 0 {
		fmt.Fprintf(&message, mailconstants.ContentTypeLineFormat, contentType)
		if !strings.HasPrefix(contentType, mailconstants.MultipartPrefix) {
			message.WriteString(mailconstants.HeaderContentTransferEncoding + mailconstants.HeaderValueSeparator + mailconstants.Base64TransferEncoding + mailconstants.CRLF + mailconstants.CRLF)
			if err := writeEncoded(&message, body); err != nil {
				return nil, err
			}
		} else {
			message.WriteString(mailconstants.CRLF)
			message.Write(body)
		}
		return message.Bytes(), nil
	}
	writer := multipart.NewWriter(&message)
	fmt.Fprintf(&message, mailconstants.MultipartMixedLineFormat, writer.Boundary())
	partHeaders := make(textproto.MIMEHeader)
	partHeaders.Set(mailconstants.HeaderContentType, contentType)
	if !strings.HasPrefix(contentType, mailconstants.MultipartPrefix) {
		partHeaders.Set(mailconstants.HeaderContentTransferEncoding, mailconstants.Base64TransferEncoding)
	}
	part, err := writer.CreatePart(partHeaders)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(contentType, mailconstants.MultipartPrefix) {
		_, err = part.Write(body)
	} else {
		err = writeEncoded(part, body)
	}
	if err != nil {
		return nil, err
	}
	for _, attachment := range s.Attachments {
		data, _ := base64.StdEncoding.DecodeString(attachment.ContentBase64)
		h := make(textproto.MIMEHeader)
		mediaType, params, _ := mime.ParseMediaType(attachment.ContentType)
		params[mailconstants.AttachmentNameParameter] = attachment.Filename
		h.Set(mailconstants.HeaderContentType, mime.FormatMediaType(mediaType, params))
		disposition := mailconstants.AttachmentDisposition
		if attachment.Inline {
			disposition = mailconstants.InlineDisposition
		}
		h.Set(mailconstants.HeaderContentDisposition, mime.FormatMediaType(disposition, map[string]string{mailconstants.AttachmentFilenameParameter: attachment.Filename}))
		h.Set(mailconstants.HeaderContentTransferEncoding, mailconstants.Base64TransferEncoding)
		if attachment.ContentID != "" {
			h.Set(mailconstants.HeaderContentID, fmt.Sprintf(mailconstants.ContentIDWrapperFormat, strings.Trim(attachment.ContentID, mailconstants.ContentIDTrimCharacters)))
		}
		part, err := writer.CreatePart(h)
		if err != nil {
			return nil, err
		}
		if err := writeEncoded(part, data); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return message.Bytes(), nil
}
