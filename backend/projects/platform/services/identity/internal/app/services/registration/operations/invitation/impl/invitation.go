package impl

import (
	"context"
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
	invitationcontract "grovehub/services/identity/internal/app/services/registration/operations/invitation"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation/internal/codec"
	codecimpl "grovehub/services/identity/internal/app/services/registration/operations/invitation/internal/codec/impl"
)

// @Service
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
		return invitationcontract.ErrDependenciesUnavailable
	}
	if utils.IsNotEqual(len(service.config.EncryptionKey), constants.EncryptionKeyBytes) {
		return invitationcontract.ErrEncryptionUnavailable
	}
	if utils.IsNull(account.TenantID) || utils.IsEmpty(*account.TenantID) || utils.IsEmpty(account.AccountID) {
		return invitationcontract.ErrAccountScopeRequired
	}

	if utils.IsNotEqual(purpose, entity.AccountSetup) && utils.IsNotEqual(purpose, entity.PasswordReset) {
		return invitationcontract.ErrInvalidPurpose
	}
	if account.Version < 1 || (utils.IsEqual(purpose, entity.PasswordReset) && utils.IsNotEqual(account.Status, entity.Active)) ||
		(utils.IsEqual(purpose, entity.AccountSetup) && utils.IsNotEqual(account.Status, entity.PendingSetup)) {
		return invitationcontract.ErrInvalidAccountState
	}

	generation, err := session.TenantGeneration(ctx, *account.TenantID)
	if err != nil {
		return err
	}

	target := service.config.SetupURL
	minutes := constants.SetupMinutes
	if utils.IsEqual(purpose, entity.PasswordReset) {
		target = service.config.ResetURL
		minutes = constants.ResetMinutes
	}

	link, err := url.Parse(target)
	if err != nil || utils.IsNotEqual(link.Scheme, "https") || utils.IsEmpty(link.Host) {
		return invitationcontract.ErrInvalidTrustedURL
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
	if utils.IsEqual(purpose, entity.PasswordReset) {
		if err := service.tokens.Invalidate(ctx, account.AccountID, entity.ResetGrant); err != nil {
			return err
		}
	}
	if utils.IsEqual(purpose, entity.AccountSetup) {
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
		Title:       constants.SetupTitle,
		Name:        name,
		Description: constants.SetupDescription,
		Button:      constants.SetupButton,
		URL:         link.String(),
		Minutes:     minutes,
	}
	if utils.IsEqual(purpose, entity.PasswordReset) {
		mail.Title = constants.ResetTitle
		mail.Description = constants.ResetDescription
		mail.Button = constants.ResetButton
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
