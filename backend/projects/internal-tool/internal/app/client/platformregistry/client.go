// Package platformregistry provides an independently deployed, project-bound Registry client.
package platformregistry

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"math"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	sdk "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/generated/platformregistry"
	core "grovehub/libs/core/gateway"
)

const responseLimit = 1 << 20

var (
	ErrDenied = errors.New("registry request denied")
	ErrConflict = errors.New("registry resource or version conflict")
	ErrUnavailable = errors.New("registry unavailable or invalid response")
	identifier = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._:-]{0,127}$")
	keyIdentifier = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_:-]{0,127}$")
)

type Config struct {
	Origin, ProjectID, Audience, Issuer, Subject, KeyID, PrivateKey string
}

type Tenant = sdk.Tenant

type Client struct {
	projectID string
	api *sdk.APIClient
}

func validID(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && id != uuid.Nil && id.String() == value
}

// New snapshots the credential and binds all operations to one project.
// It never accepts browser identity or grants privileges locally.
func New(c Config) (*Client, error) {
	origin, err := url.Parse(c.Origin)
	if err != nil || origin.Hostname() == "" || origin.User != nil || origin.Opaque != "" ||
		origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" ||
		origin.RawFragment != "" || origin.RawPath != "" || (origin.Path != "" && origin.Path != "/") ||
		(origin.Scheme != "https" && !(origin.Scheme == "http" && (origin.Hostname() == "127.0.0.1" || origin.Hostname() == "::1"))) ||
		!validID(c.ProjectID) || !identifier.MatchString(c.Issuer) || !identifier.MatchString(c.Subject) ||
		!keyIdentifier.MatchString(c.KeyID) || c.Audience == "" || strings.TrimSpace(c.Audience) != c.Audience {
		return nil, ErrDenied
	}
	key, err := base64.RawURLEncoding.Strict().DecodeString(c.PrivateKey)
	if err != nil || len(key) != ed25519.PrivateKeySize || !bytes.Equal(key, ed25519.NewKeyFromSeed(key[:ed25519.SeedSize])) {
		return nil, ErrDenied
	}
	base := http.DefaultTransport.(*http.Transport).Clone()
	base.Proxy = nil
	httpClient, err := core.NewWorkloadHTTPClient(&core.WorkloadTransport{
		Origin: origin, Audience: c.Audience, Issuer: c.Issuer, Subject: c.Subject,
		KeyID: c.KeyID, PrivateKey: ed25519.PrivateKey(key), Base: base,
		Policy: func(r *http.Request) (core.WorkloadClaims, error) { return policy(c.ProjectID, r) },
	})
	if err != nil { return nil, ErrDenied }
	httpClient.Transport = boundedTransport{base: httpClient.Transport}
	cfg := sdk.NewConfiguration()
	cfg.Servers = sdk.ServerConfigurations{{URL: strings.TrimRight(origin.String(), "/")}}
	cfg.HTTPClient = httpClient
	return &Client{projectID: c.ProjectID, api: sdk.NewAPIClient(cfg)}, nil
}

func policy(projectID string, r *http.Request) (core.WorkloadClaims, error) {
	if r == nil || r.URL == nil || r.URL.RawPath != "" || r.URL.RawQuery != "" ||
		r.URL.ForceQuery || r.URL.Fragment != "" || len(r.Header.Values("Cookie")) != 0 ||
		len(r.Header.Values("X-GH-Identity-Proof")) != 0 {
		return core.WorkloadClaims{}, ErrDenied
	}
	prefix := "/registry/restricted/projects/" + projectID + "/tenants"
	path := r.URL.Path
	claims := core.WorkloadClaims{TargetProjectID: projectID, RequestMethod: r.Method, RequestURI: r.URL.RequestURI()}
	if r.Method == http.MethodPost && path == prefix {
		claims.TargetScope = "PROJECT"
		claims.Scopes = []string{"registry.tenant.create"}
		return claims, nil
	}
	if !strings.HasPrefix(path, prefix+"/") { return core.WorkloadClaims{}, ErrDenied }
	suffix := strings.TrimPrefix(path, prefix+"/")
	if r.Method == http.MethodGet && validID(suffix) {
		claims.TargetScope = "TENANT"
		claims.TargetTenantID = suffix
		claims.Scopes = []string{"registry.tenant.read"}
		return claims, nil
	}
	if r.Method == http.MethodPatch && strings.HasSuffix(suffix, "/status") {
		tenantID := strings.TrimSuffix(suffix, "/status")
		if validID(tenantID) {
			claims.TargetScope = "TENANT"
			claims.TargetTenantID = tenantID
			claims.Scopes = []string{"registry.tenant.status"}
			return claims, nil
		}
	}
	return core.WorkloadClaims{}, ErrDenied
}

type boundedTransport struct { base http.RoundTripper }

func (t boundedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	response, err := t.base.RoundTrip(r)
	if err != nil { return nil, err }
	if response == nil || response.Body == nil { return nil, ErrUnavailable }
	defer response.Body.Close()
	if response.StatusCode < 200 || (response.StatusCode >= 300 && response.StatusCode < 400) || response.StatusCode >= 600 {
		return nil, ErrUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, responseLimit+1))
	if err != nil || len(raw) > responseLimit { return nil, ErrUnavailable }
	response.Body = io.NopCloser(bytes.NewReader(raw))
	return response, nil
}

func (c *Client) Get(ctx context.Context, tenantID string) (Tenant, error) {
	if c == nil || ctx == nil || ctx.Err() != nil || !validID(tenantID) { return Tenant{}, ErrDenied }
	result, response, err := c.api.DefaultAPI.GetTenant(ctx, c.projectID, tenantID).Execute()
	value, err := c.result(result, response, err, http.StatusOK)
	if err != nil { return Tenant{}, err }
	if value.TenantId != tenantID { return Tenant{}, ErrUnavailable }
	return value, nil
}

// Create ensures a technical tenant for the immutable project/reference pair.
// An explicit retry returns the current state; it does not reactivate or reset a tenant.
func (c *Client) Create(ctx context.Context, reference string) (Tenant, error) {
	if c == nil || ctx == nil || ctx.Err() != nil || reference == "" || len(reference) > 128 ||
		!utf8.ValidString(reference) || strings.TrimSpace(reference) != reference || strings.ContainsFunc(reference, unicode.IsControl) {
		return Tenant{}, ErrDenied
	}
	result, response, err := c.api.DefaultAPI.CreateTenant(ctx, c.projectID).TenantCreateInput(sdk.TenantCreateInput{ExternalReference: reference}).Execute()
	value, err := c.result(result, response, err, http.StatusCreated)
	if err != nil { return Tenant{}, err }
	if value.ExternalReference != reference || (value.Version == 1 && (string(value.Status) != "DISABLED" || value.SessionGeneration != 1)) {
		return Tenant{}, ErrUnavailable
	}
	return value, nil
}

// ChangeStatus uses the Registry version, never the School metadata version.
func (c *Client) ChangeStatus(ctx context.Context, tenantID string, version int64, status string) (Tenant, error) {
	if c == nil || ctx == nil || ctx.Err() != nil || !validID(tenantID) || version < 1 || version == math.MaxInt64 || (status != "ACTIVE" && status != "DISABLED") {
		return Tenant{}, ErrDenied
	}
	input := sdk.StatusInput{ExpectedVersion: version, Status: sdk.LifecycleStatus(status)}
	result, response, err := c.api.DefaultAPI.ChangeTenantStatus(ctx, c.projectID, tenantID).StatusInput(input).Execute()
	value, err := c.result(result, response, err, http.StatusOK)
	if err != nil { return Tenant{}, err }
	if value.TenantId != tenantID || value.Version != version+1 || string(value.Status) != status { return Tenant{}, ErrUnavailable }
	return value, nil
}

func (c *Client) result(result *sdk.TenantResponse, response *http.Response, err error, expected int) (Tenant, error) {
	if response != nil && response.Body != nil { defer response.Body.Close() }
	if response == nil { return Tenant{}, ErrUnavailable }
	switch response.StatusCode {
	case http.StatusForbidden, http.StatusUnauthorized, http.StatusNotFound, http.StatusBadRequest:
		return Tenant{}, ErrDenied
	case http.StatusConflict:
		return Tenant{}, ErrConflict
	}
	if err != nil || response.StatusCode != expected || result == nil || !result.Success { return Tenant{}, ErrUnavailable }
	value := result.Data
	if value.ProjectId != c.projectID || !validID(value.TenantId) || value.Version < 1 || value.SessionGeneration < 1 ||
		(string(value.Status) != "ACTIVE" && string(value.Status) != "DISABLED") {
		return Tenant{}, ErrUnavailable
	}
	return value, nil
}
