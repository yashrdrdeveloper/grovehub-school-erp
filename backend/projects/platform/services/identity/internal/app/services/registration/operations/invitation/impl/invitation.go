package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"net/url"
	"time"

	"github.com/google/uuid"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/config"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"

	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation"
	passwordtokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	registration "grovehub/services/identity/internal/app/services/registration"
	invitationcontract "grovehub/services/identity/internal/app/services/registration/operations/invitation"
	mailhelpers "grovehub/services/identity/internal/app/services/registration/operations/invitation/helpers"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation/internal/codec"
	codecimpl "grovehub/services/identity/internal/app/services/registration/operations/invitation/internal/codec/impl"
)

// @Service
type Service struct {
	tokens passwordtokenrepo.Repository
	mail   invitationrepo.Repository
	config config.Config
	codec  codec.Codec
	unit   coredatabase.UnitOfWork
	audit  auditproducer.Producer
}

var _ registration.InvitationSender = (*Service)(nil)

func New(tokens passwordtokenrepo.Repository, mail invitationrepo.Repository, config config.Config, unit coredatabase.UnitOfWork, audit auditproducer.Producer) registration.InvitationSender {
	return &Service{tokens: tokens, mail: mail, config: config, codec: codecimpl.New(config.EncryptionKey), unit: unit, audit: audit}
}

func (service *Service) Queue(ctx context.Context, account entity.Account, purpose authconstants.TokenPurpose, name string) error {
	if utils.IsNull(ctx) || utils.IsNull(service) || utils.IsNull(service.codec) || utils.IsNull(service.tokens) || utils.IsNull(service.mail) || utils.IsNull(service.unit) || utils.IsNull(service.audit) {
		return invitationcontract.ErrDependenciesUnavailable
	}
	if utils.IsNotEqual(len(service.config.EncryptionKey), authconstants.EncryptionKeyBytes) {
		return invitationcontract.ErrEncryptionUnavailable
	}
	if utils.IsNull(account.TenantID) || utils.IsEmpty(*account.TenantID) || utils.IsEmpty(account.AccountID) {
		return invitationcontract.ErrAccountScopeRequired
	}

	if utils.IsNotEqual(purpose, authconstants.AccountSetup) && utils.IsNotEqual(purpose, authconstants.PasswordReset) {
		return invitationcontract.ErrInvalidPurpose
	}
	if account.Version < 1 || (utils.IsEqual(purpose, authconstants.PasswordReset) && utils.IsNotEqual(account.Status, domainconstants.Active)) ||
		(utils.IsEqual(purpose, authconstants.AccountSetup) && utils.IsNotEqual(account.Status, domainconstants.PendingSetup)) {
		return invitationcontract.ErrInvalidAccountState
	}

	generation, err := session.TenantGeneration(ctx, *account.TenantID)
	if err != nil {
		return err
	}

	target := service.config.SetupURL
	minutes := authconstants.SetupMinutes
	if utils.IsEqual(purpose, authconstants.PasswordReset) {
		target = service.config.ResetURL
		minutes = authconstants.ResetMinutes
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
	version := &account.Version
	now := time.Now().UTC()

	// A fragment avoids sending the secret in the initial HTTP GET URL.
	link.Fragment = authconstants.ProofFragment + "=" + url.QueryEscape(token)
	mail := invitationcontract.Content{
		Title:       authconstants.SetupTitle,
		Name:        name,
		Description: authconstants.SetupDescription,
		Button:      authconstants.SetupButton,
		URL:         link.String(),
		Minutes:     minutes,
	}
	if utils.IsEqual(purpose, authconstants.PasswordReset) {
		mail.Title = authconstants.ResetTitle
		mail.Description = authconstants.ResetDescription
		mail.Button = authconstants.ResetButton
	}

	nonce, ciphertext, err := service.codec.Encrypt(account.AccountID, mail)
	if err != nil {
		return err
	}
	messageID := uuid.NewString()
	entry := entity.Invitation{
		ID:            messageID,
		AccountID:     account.AccountID,
		Email:         account.Email,
		Purpose:       string(purpose),
		Nonce:         nonce,
		Ciphertext:    ciphertext,
		NextAttemptAt: now,
		CreatedAt:     now,
	}
	return service.unit.Run(ctx, func(tx context.Context) error {
		if err := service.tokens.Invalidate(tx, account.AccountID, purpose); err != nil {
			return err
		}
		if utils.IsEqual(purpose, authconstants.PasswordReset) {
			if err := service.tokens.Invalidate(tx, account.AccountID, authconstants.ResetGrant); err != nil {
				return err
			}
		}
		if utils.IsEqual(purpose, authconstants.AccountSetup) {
			if err := service.tokens.Invalidate(tx, account.AccountID, authconstants.SetupGrant); err != nil {
				return err
			}
		}
		if err := service.tokens.Issue(tx, entity.PasswordToken{TokenHash: tokenHash, AccountID: account.AccountID, Purpose: purpose, AccountVersion: version, SessionGeneration: generation, ExpiresAt: now.Add(time.Duration(minutes) * time.Minute), CreatedAt: now}); err != nil {
			return err
		}
		if err := service.mail.Queue(tx, entry); err != nil {
			return err
		}
		return mailhelpers.RecordDelivery(tx, service.audit, *account.TenantID, entry, eventconstants.Queued, "", nil, now)
	})
}
