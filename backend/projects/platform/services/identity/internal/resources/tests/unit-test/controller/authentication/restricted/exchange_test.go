package controller_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/controller/authentication/restricted/impl"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	auth "grovehub/services/identity/internal/app/services/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
	cookieconstants "grovehub/services/identity/internal/app/transport/cookies/constants"
)

type exchangeService struct {
	auth.Service
	calls   int
	proof   string
	purpose string
	err     error
}

func (service *exchangeService) Exchange(_ context.Context, proof, purpose string) (auth.Grant, error) {
	service.calls++
	service.proof, service.purpose = proof, purpose
	return auth.Grant{Secret: "grant-secret", Data: dto.GrantResult{}}, service.err
}

type cookieManager struct {
	proofPrefix string
	grant       []string
}

func (*cookieManager) Issue(http.ResponseWriter, string, string, string) {}
func (*cookieManager) ClearSession(http.ResponseWriter)                  {}
func (*cookieManager) Read(*http.Request, string) string                 { return "" }
func (manager *cookieManager) SetGrant(_ http.ResponseWriter, name, path, secret string) {
	manager.grant = []string{name, path, secret}
}
func (*cookieManager) ClearGrant(http.ResponseWriter, string, string) {}
func (manager *cookieManager) Proof(_ *http.Request, prefix string) string {
	manager.proofPrefix = prefix
	return "one-time-proof"
}

var _ cookies.Manager = (*cookieManager)(nil)

func TestExchangePreparesCSRFBeforeConsumingProof(t *testing.T) {
	service := &exchangeService{}
	manager := &cookieManager{}
	controller := impl.NewWithSecretGenerator(service, manager, func(int) (string, error) {
		return "", errors.New("entropy unavailable")
	})
	recorder := httptest.NewRecorder()
	controller.RecoveryExchange(recorder, httptest.NewRequest(http.MethodPost, "/identity/public/auth/recovery/exchange", nil))
	if service.calls != 0 {
		t.Fatal("proof exchange ran before CSRF preparation")
	}
	if len(manager.grant) != 0 {
		t.Fatal("grant cookie was issued after CSRF preparation failed")
	}
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("secret generation failure status = %d, want 500", recorder.Code)
	}
}

func TestExchangeFailureDoesNotIssueGrantCookies(t *testing.T) {
	service := &exchangeService{err: auth.ErrInvalidProof}
	manager := &cookieManager{}
	controller := impl.NewWithSecretGenerator(service, manager, func(int) (string, error) { return "csrf-secret", nil })
	recorder := httptest.NewRecorder()
	controller.InvitationExchange(recorder, httptest.NewRequest(http.MethodPost, "/identity/public/auth/invitation/exchange", nil))
	if service.calls != 1 || manager.proofPrefix == "" {
		t.Fatal("invitation proof was not passed to the exchange service")
	}
	if len(manager.grant) != 0 {
		t.Fatal("failed proof exchange issued grant cookies")
	}
	if recorder.Code != http.StatusUnauthorized && recorder.Code != http.StatusBadRequest {
		t.Fatalf("invalid proof status = %d, want a client authentication failure", recorder.Code)
	}
}

func TestRecoveryAndInvitationUseSeparateProofPurposes(t *testing.T) {
	for _, testCase := range []struct {
		name, purpose, cookie, path string
		handler                     func(http.ResponseWriter, *http.Request)
	}{
		{name: "recovery", purpose: authconstants.RecoveryPurpose, cookie: cookies.ResetCookie, path: cookieconstants.ResetGrantPath},
		{name: "invitation", purpose: authconstants.InvitationPurpose, cookie: cookies.SetupCookie, path: cookieconstants.SetupGrantPath},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			service := &exchangeService{}
			manager := &cookieManager{}
			controller := impl.NewWithSecretGenerator(service, manager, func(int) (string, error) { return "csrf-secret", nil })
			if testCase.name == "recovery" {
				testCase.handler = controller.RecoveryExchange
			} else {
				testCase.handler = controller.InvitationExchange
			}
			recorder := httptest.NewRecorder()
			testCase.handler(recorder, httptest.NewRequest(http.MethodPost, "/", nil))
			if service.purpose != testCase.purpose {
				t.Fatalf("exchange purpose = %q, want %q", service.purpose, testCase.purpose)
			}
			if service.proof != "one-time-proof" || manager.proofPrefix == "" {
				t.Fatal("proof cookie was not exchanged")
			}
			if len(manager.grant) != 3 || manager.grant[0] != testCase.cookie || manager.grant[1] != testCase.path || manager.grant[2] != "grant-secret" {
				t.Fatalf("grant cookie = %v", manager.grant)
			}
			csrfIssued := false
			for _, cookie := range recorder.Result().Cookies() {
				if cookie.Name == cookies.CSRFName {
					csrfIssued = true
					if cookie.MaxAge != cookieconstants.GrantMaxAge || cookie.HttpOnly || !cookie.Secure || cookie.Path != cookieconstants.SessionPath || cookie.SameSite != http.SameSiteStrictMode {
						t.Fatalf("CSRF cookie attributes changed: %#v", cookie)
					}
				}
			}
			if !csrfIssued {
				t.Fatal("CSRF cookie not issued")
			}
			if recorder.Code != http.StatusOK {
				t.Fatalf("success status = %d", recorder.Code)
			}
		})
	}
}
