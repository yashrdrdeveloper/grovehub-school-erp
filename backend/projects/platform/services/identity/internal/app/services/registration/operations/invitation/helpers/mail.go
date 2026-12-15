package helpers

import (
	"bytes"
	"context"
	"html/template"

	integrationclient "grovehub/services/identity/internal/app/accessor/integration"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/resources"
)

type Mail struct {
	DeliveryID  string
	Title       string
	Name        string
	Description string
	Button      string
	URL         string
	Minutes     int
}

func RenderMail(mail Mail) (string, error) {
	template, err := template.ParseFS(resources.Templates, "templates/registration/password_setup.html")
	if err != nil {
		return "", err
	}

	var buffer bytes.Buffer
	if err := template.Execute(&buffer, mail); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

// Send renders the resource-owned template and delegates to Integration's
// public typed client. The underlying provider owns Gmail/Outlook transport.
func Send(ctx context.Context, client integrationclient.Accessor, tenantID string, recipient string, mail Mail) error {
	if client == nil || tenantID == "" {
		return errorconstants.ErrMailServiceUnavailable
	}

	html, err := RenderMail(mail)
	if err != nil {
		return err
	}

	_, err = client.SendSystemMail(ctx, tenantID, integrationclient.SystemMailRequest{
		DeliveryID: mail.DeliveryID,
		Recipients: []string{recipient},
		Subject:    mail.Title,
		HTMLBody:   html,
		TextBody:   mail.Description + "\n" + mail.URL,
	})
	return err
}
