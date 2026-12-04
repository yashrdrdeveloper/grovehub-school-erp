package invitation

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/config"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	constants "grovehub/services/identity/internal/app/constants/invitation"
	dto "grovehub/services/identity/internal/app/dto/invitation"
	"grovehub/services/identity/internal/app/entity"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation"
	passwordtokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	registration "grovehub/services/identity/internal/app/services/registration"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation/internal/codec"
	codecimpl "grovehub/services/identity/internal/app/services/registration/operations/invitation/internal/codec/impl"
)

type Service struct {
	tokens passwordtokenrepo.Repository
	mail   invitationrepo.Repository
	config config.Config
	codec  codec.Codec
}

var _ registration.InvitationSender = (*Service)(nil)

func New(tokens passwordtokenrepo.Repository, mail invitationrepo.Repository, config config.Config) registration.InvitationSender {
	return &Service{tokens: tokens, mail: mail, config: config, codec: codecimpl.New(config.EncryptionKey)}
}

func (service *Service) Queue(ctx context.Context, account entity.Account, purpose entity.TokenPurpose, name string) error {
	if utils.IsNull(ctx) || utils.IsNull(service) || utils.IsNull(service.codec) || utils.IsNull(service.tokens) || utils.IsNull(service.mail) {
		return errors.New("invitation dependencies unavailable")
	}
	if len(service.config.EncryptionKey) != constants.EncryptionKeyBytes {
		return errors.New("invitation encryption unavailable")
	}
	if utils.IsNull(account.TenantID) || utils.IsEmpty(*account.TenantID) || utils.IsEmpty(account.AccountID) {
		return errors.New("invitation requires a tenant-scoped account")
	}

	if purpose != entity.AccountSetup && purpose != entity.PasswordReset {
		return errors.New("invalid invitation purpose")
	}
	if account.Version < 1 || (purpose == entity.PasswordReset && account.Status != entity.Active) ||
		(purpose == entity.AccountSetup && account.Status != entity.PendingSetup) {
		return errors.New("invalid invitation account state")
	}

	generation, err := session.TenantGeneration(ctx, *account.TenantID)
	if err != nil {
		return err
	}

	target := service.config.SetupURL
	minutes := constants.SetupMinutes
	if purpose == entity.PasswordReset {
		target = service.config.ResetURL
		minutes = constants.ResetMinutes
	}

	link, err := url.Parse(target)
	if err != nil || link.Scheme != "https" || link.Host == "" {
		return errors.New("invalid trusted reset/setup URL")
	}
	token, err := secrets.NewSecret(authconstants.ProofSecretBytes)
	if err != nil {
		return err
	}
	tokenHash, err := secrets.Digest(token, authconstants.ProofSecretBytes)
	if err != nil {
		return err
	}
	if err := service.tokens.Invalidate(ctx, account.AccountID, purpose); err != nil {
		return err
	}

	version := &account.Version
	if purpose == entity.PasswordReset {
		if err := service.tokens.Invalidate(ctx, account.AccountID, entity.ResetGrant); err != nil {
			return err
		}
	}
	if purpose == entity.AccountSetup {
		if err := service.tokens.Invalidate(ctx, account.AccountID, entity.SetupGrant); err != nil {
			return err
		}
	}
	now := time.Now().UTC()
	if err := service.tokens.Issue(ctx, entity.PasswordToken{
		TokenHash:         tokenHash,
		AccountID:         account.AccountID,
		Purpose:           purpose,
		AccountVersion:    version,
		SessionGeneration: generation,
		ExpiresAt:         now.Add(time.Duration(minutes) * time.Minute),
		CreatedAt:         now,
	}); err != nil {
		return err
	}

	// A fragment avoids sending the secret in the initial HTTP GET URL.
	link.Fragment = constants.ProofFragment + "=" + url.QueryEscape(token)
	mail := dto.Content{
		Title:       "Welcome to GrooveHub",
		Name:        name,
		Description: "Your GrooveHub school account is ready. Choose your password to finish setup.",
		Button:      "Set up your account",
		URL:         link.String(),
		Minutes:     minutes,
	}
	if purpose == entity.PasswordReset {
		mail.Title = "Reset your GrooveHub password"
		mail.Description = "You requested to reset your GrooveHub password."
		mail.Button = "Reset password"
	}

	nonce, ciphertext, err := service.codec.Encrypt(account.AccountID, mail)
	if err != nil {
		return err
	}
	messageID := uuid.NewString()
	return service.mail.Queue(ctx, entity.Invitation{
		ID:            messageID,
		AccountID:     account.AccountID,
		Email:         account.Email,
		Purpose:       string(purpose),
		Nonce:         nonce,
		Ciphertext:    ciphertext,
		NextAttemptAt: now,
		CreatedAt:     now,
	})
}
