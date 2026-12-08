package impl_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	auth "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
	cookieconstants "grovehub/services/identity/internal/app/transport/cookies/constants"
	"grovehub/services/identity/internal/app/transport/cookies/impl"
)

func TestSessionCookieLifecycle(t *testing.T) {
	manager := impl.New()
	for _, csrf := range []string{"csrf-proof", ""} {
		rec := httptest.NewRecorder()
		manager.Issue(rec, "access-proof", "refresh-proof", csrf)
		got := rec.Result().Cookies()
		count := 2
		if csrf != "" {
			count++
		}
		if len(got) != count || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected issuance: %v", got)
		}
		expected := []http.Cookie{
			{Name: cookies.AccessCookie, Value: "access-proof", Path: cookieconstants.SessionPath, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: auth.AccessMaxAge},
			{Name: cookies.RefreshCookie, Value: "refresh-proof", Path: cookieconstants.RefreshPath, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: auth.RefreshMaxAge},
			{Name: cookies.CSRFName, Value: csrf, Path: cookieconstants.SessionPath, Secure: true, SameSite: http.SameSiteStrictMode, MaxAge: auth.RefreshMaxAge},
		}
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		for i, cookie := range got {
			assertCookie(t, cookie, expected[i])
			request.AddCookie(cookie)
			if manager.Read(request, cookie.Name) != expected[i].Value {
				t.Fatal("cookie read did not preserve issued value")
			}
		}
		if manager.Read(request, "missing") != "" {
			t.Fatal("missing cookie must return empty value")
		}
	}
	rec := httptest.NewRecorder()
	manager.ClearSession(rec)
	got := rec.Result().Cookies()
	if len(got) != 3 || rec.Header().Get(cookieconstants.HeaderCacheControl) != cookieconstants.DirectiveNoStore {
		t.Fatalf("unexpected clearing response: %v", got)
	}
	for i, name := range []string{cookies.AccessCookie, cookies.RefreshCookie, cookies.CSRFName} {
		path := cookieconstants.SessionPath
		if name == cookies.RefreshCookie {
			path = cookieconstants.RefreshPath
		}
		assertCookie(t, got[i], http.Cookie{Name: name, Path: path, Secure: true, HttpOnly: name != cookies.CSRFName, SameSite: http.SameSiteStrictMode, MaxAge: -1})
	}
}

func TestGrantCookieLifecycle(t *testing.T) {
	manager := impl.New()
	for _, grant := range []struct{ name, path string }{
		{cookies.ResetCookie, cookieconstants.ResetGrantPath},
		{cookies.SetupCookie, cookieconstants.SetupGrantPath},
	} {
		rec := httptest.NewRecorder()
		manager.SetGrant(rec, grant.name, grant.path, "grant-proof")
		got := rec.Result().Cookies()
		if len(got) != 1 || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("grant issuance requires exactly one non-cacheable cookie")
		}
		assertCookie(t, got[0], http.Cookie{Name: grant.name, Path: grant.path, Value: "grant-proof", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: cookieconstants.GrantMaxAge})
		rec = httptest.NewRecorder()
		manager.ClearGrant(rec, grant.name, grant.path)
		got = rec.Result().Cookies()
		if len(got) != 1 || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("grant clearing requires exactly one non-cacheable cookie")
		}
		assertCookie(t, got[0], http.Cookie{Name: grant.name, Path: grant.path, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: -1})
	}
}

func TestProofHeader(t *testing.T) {
	manager := impl.New()
	for _, tc := range []struct{ header, want string }{
		{"", ""}, {"Bearer token", ""}, {"Proof", ""}, {"proof token", ""}, {"Proof ", ""}, {"Proof token", "token"},
	} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("Authorization", tc.header)
		if got := manager.Proof(request, "Proof"); got != tc.want {
			t.Errorf("header %q: got %q, want %q", tc.header, got, tc.want)
		}
	}
}

func assertCookie(t *testing.T, got *http.Cookie, want http.Cookie) {
	t.Helper()
	if got.Name != want.Name || got.Value != want.Value || got.Path != want.Path || got.MaxAge != want.MaxAge ||
		got.Secure != want.Secure || got.HttpOnly != want.HttpOnly || got.SameSite != want.SameSite || got.Domain != "" {
		t.Fatalf("cookie %s does not match security attributes: %+v", want.Name, got)
	}
}
