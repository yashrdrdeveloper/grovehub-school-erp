package delivery

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"

	sdk "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/internal/generated/audit"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/services"
	core "grovehub/libs/core/gateway"
)

const receiptCapability = "audit.receipt.write"

func newPublisher(c Config) (func(context.Context, sdk.MutationReceiptInput) (int, error), error) {
	origin, err := url.Parse(c.Origin)
	if err != nil || origin.Hostname() == "" || origin.User != nil || origin.RawQuery != "" ||
		origin.ForceQuery || origin.Fragment != "" || origin.RawPath != "" ||
		(origin.Path != "" && origin.Path != "/") ||
		(origin.Scheme != "https" && !(origin.Scheme == "http" && (origin.Hostname() == "127.0.0.1" || origin.Hostname() == "::1"))) {
		return nil, errors.New("invalid receipt origin")
	}
	key, err := base64.RawURLEncoding.DecodeString(c.PrivateKey)
	if err != nil || len(key) != ed25519.PrivateKeySize || !services.ValidID(c.ProjectID) ||
		!services.ValidID(c.SchoolID) || c.KeyID == "" || c.Audience == "" || c.Issuer == "" || c.Subject == "" {
		return nil, errors.New("invalid scoped receipt credential")
	}

	path := "/audit/restricted/projects/" + c.ProjectID + "/tenants/" + c.SchoolID + "/mutation-receipts"
	base := http.DefaultTransport.(*http.Transport).Clone()
	base.Proxy = nil
	transport := &core.WorkloadTransport{
		Origin: origin, KeyID: c.KeyID, Issuer: c.Issuer, Subject: c.Subject, Audience: c.Audience,
		PrivateKey: ed25519.PrivateKey(key), Base: base,
		Policy: func(r *http.Request) (core.WorkloadClaims, error) {
			if r == nil || r.URL == nil || r.Method != http.MethodPost || r.URL.Path != path ||
				r.URL.RawPath != "" || r.URL.RawQuery != "" || r.URL.ForceQuery ||
				len(r.Header.Values("Cookie")) != 0 || len(r.Header.Values("X-GH-Identity-Proof")) != 0 {
				return core.WorkloadClaims{}, core.ErrWorkloadDenied
			}
			return core.WorkloadClaims{
				Scopes: []string{receiptCapability}, TargetScope: "TENANT", TargetProjectID: c.ProjectID,
				TargetTenantID: c.SchoolID, RequestMethod: r.Method, RequestURI: r.URL.RequestURI(),
			}, nil
		},
	}
	client, err := core.NewWorkloadHTTPClient(transport)
	if err != nil {
		return nil, err
	}
	client.Transport = bounded{client.Transport}
	cfg := sdk.NewConfiguration()
	cfg.Servers = sdk.ServerConfigurations{{URL: strings.TrimRight(origin.String(), "/")}}
	cfg.HTTPClient = client
	api := sdk.NewAPIClient(cfg)
	return func(ctx context.Context, body sdk.MutationReceiptInput) (int, error) {
		if body.ResourceId != c.SchoolID {
			return 0, core.ErrWorkloadDenied
		}
		resp, err := api.DefaultAPI.RecordMutationReceipt(ctx, c.ProjectID, c.SchoolID).MutationReceiptInput(body).Execute()
		if resp == nil {
			return 0, errors.New("receipt unavailable")
		}
		if resp.Body != nil {
			defer resp.Body.Close()
		}
		if resp.StatusCode == http.StatusNoContent && err != nil {
			return 0, errors.New("invalid receipt acknowledgment")
		}
		return resp.StatusCode, nil
	}, nil
}
