package audit

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/entity"
	sdk "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/generated/audit"
	core "grovehub/libs/core/gateway"
)

type ReceiptConfig struct {
	Config
	Audience, Issuer, Subject string
}

type ReceiptSearchInput struct {
	entity.PageRequest
	ProjectID string `json:"projectId"`
	TenantID string `json:"tenantId"`
	ResourceType string `json:"resourceType,omitempty"`
	ResourceID string `json:"resourceId,omitempty"`
	Operation string `json:"operation,omitempty"`
}

func validReceiptID(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && id != uuid.Nil && id.String() == value
}

func validFilter(value string, max int) bool {
	return len(value) <= max && strings.TrimSpace(value) == value && !strings.ContainsAny(value, "\x00\r\n\t")
}

func (in ReceiptSearchInput) Normalize() (ReceiptSearchInput, bool) {
	page, ok := in.PageRequest.Normalize()
	in.PageRequest = page
	return in, ok && validReceiptID(in.ProjectID) && validReceiptID(in.TenantID) &&
		validFilter(in.ResourceType,128) && validFilter(in.ResourceID,256) && validFilter(in.Operation,128)
}

type ReceiptReader func(context.Context, ReceiptSearchInput) (*sdk.MutationReceiptPage, error)

func NewReceiptReader(c ReceiptConfig) (ReceiptReader, error) {
	if c == (ReceiptConfig{}) {
		return nil, nil
	}
	origin, err := url.Parse(c.Origin)
	if err != nil || origin.Hostname() == "" || origin.User != nil || origin.RawQuery != "" ||
		origin.ForceQuery || origin.Fragment != "" || origin.RawPath != "" ||
		(origin.Path != "" && origin.Path != "/") ||
		(origin.Scheme != "https" && !(origin.Scheme == "http" && (origin.Hostname() == "127.0.0.1" || origin.Hostname() == "::1"))) {
		return nil, errors.New("invalid receipt reader origin")
	}
	key, err := base64.RawURLEncoding.DecodeString(c.PrivateKey)
	if err != nil || len(key) != ed25519.PrivateKeySize || c.KeyID == "" || c.Audience == "" || c.Issuer == "" || c.Subject == "" {
		return nil, errors.New("invalid receipt reader credential")
	}
	base := http.DefaultTransport.(*http.Transport).Clone()
	base.Proxy = nil
	client, err := core.NewWorkloadHTTPClient(&core.WorkloadTransport{
		Origin: origin, KeyID: c.KeyID, Issuer: c.Issuer, Subject: c.Subject, Audience: c.Audience,
		PrivateKey: ed25519.PrivateKey(key), Base: base, Policy: receiptReadPolicy,
	})
	if err != nil {
		return nil, err
	}
	client.Transport = receiptResponseTransport{base: client.Transport}
	cfg := sdk.NewConfiguration()
	cfg.Servers = sdk.ServerConfigurations{{URL: strings.TrimRight(origin.String(), "/")}}
	cfg.HTTPClient = client
	api := sdk.NewAPIClient(cfg)

	return func(ctx context.Context, p ReceiptSearchInput) (*sdk.MutationReceiptPage, error) {
		p, ok := p.Normalize()
		if !ok {
			return nil, errors.New("invalid scoped receipt search")
		}
		input := sdk.MutationReceiptSearchInput{PageNumber: int32(p.PageNumber), RowSize: int32(p.RowSize)}
		if p.ResourceType != "" { input.SetResourceType(p.ResourceType) }
		if p.ResourceID != "" { input.SetResourceId(p.ResourceID) }
		if p.Operation != "" { input.SetOperation(p.Operation) }
		result, response, err := api.DefaultAPI.SearchMutationReceipts(ctx, p.ProjectID, p.TenantID).MutationReceiptSearchInput(input).Execute()
		if response != nil && response.Body != nil { defer response.Body.Close() }
		if err != nil || response == nil || response.StatusCode != http.StatusOK || result == nil || !result.Success {
			return nil, errors.New("central audit unavailable or denied")
		}
		page := result.Data
		if page.PageNumber != int32(p.PageNumber) || page.RowSize != int32(p.RowSize) || len(page.Records) > p.RowSize {
			return nil, errors.New("invalid scoped receipt page")
		}
		for _, record := range page.Records {
			if record.ProjectId != p.ProjectID || record.TenantId != p.TenantID {
				return nil, errors.New("receipt ownership mismatch")
			}
		}
		return &page, nil
	}, nil
}

func receiptReadPolicy(r *http.Request) (core.WorkloadClaims, error) {
	if r == nil || r.URL == nil || r.Method != http.MethodPost || r.URL.RawPath != "" ||
		r.URL.RawQuery != "" || r.URL.ForceQuery || len(r.Header.Values("Cookie")) != 0 ||
		len(r.Header.Values("X-GH-Identity-Proof")) != 0 {
		return core.WorkloadClaims{}, core.ErrWorkloadDenied
	}
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 9 || parts[0] != "" || parts[1] != "audit" || parts[2] != "restricted" ||
		parts[3] != "projects" || !validReceiptID(parts[4]) || parts[5] != "tenants" ||
		!validReceiptID(parts[6]) || parts[7] != "mutation-receipts" || parts[8] != "search" {
		return core.WorkloadClaims{}, core.ErrWorkloadDenied
	}
	return core.WorkloadClaims{
		Scopes: []string{"audit.receipt.read"}, TargetScope: "TENANT", TargetProjectID: parts[4],
		TargetTenantID: parts[6], RequestMethod: r.Method, RequestURI: r.URL.RequestURI(),
	}, nil
}

type receiptResponseTransport struct { base http.RoundTripper }

func (t receiptResponseTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(r)
	if err != nil { return nil, err }
	if resp == nil || resp.Body == nil { return nil, errors.New("missing receipt response") }
	defer resp.Body.Close()
	const limit = 8 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(raw) > limit { return nil, errors.New("invalid receipt response") }
	resp.Body = io.NopCloser(strings.NewReader(string(raw)))
	return resp, nil
}
