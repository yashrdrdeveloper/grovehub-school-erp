// Package audit wraps the provider-owned generated Audit API client.
package audit

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	sdk "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/generated/audit"
	core "grovehub/libs/core/gateway"
)

type Config struct { Origin, KeyID, PrivateKey string }

type ProjectConfig struct {
	Config
	ProjectID, Audience, Issuer, Subject string
}

type Activity struct {
	EventID, ActorID, ResourceID, Operation string
	CorrelationID *string
	OccurredAt time.Time
}

type Publisher func(context.Context,Activity)(int,error)

func projectPath(projectID string) string { return "/audit/restricted/projects/"+projectID+"/activities" }

func projectPolicy(projectID,path,capability string) func(*http.Request)(core.WorkloadClaims,error) {
	return func(r *http.Request)(core.WorkloadClaims,error) {
		if r == nil || r.URL == nil || r.Method != http.MethodPost || r.URL.Path != path ||
			r.URL.RawPath != "" || r.URL.RawQuery != "" || r.URL.ForceQuery ||
			len(r.Header.Values("Cookie")) != 0 || len(r.Header.Values("X-GH-Identity-Proof")) != 0 {
			return core.WorkloadClaims{},core.ErrWorkloadDenied
		}
		return core.WorkloadClaims{Scopes:[]string{capability},TargetScope:"PROJECT",TargetProjectID:projectID,
			RequestMethod:r.Method,RequestURI:r.URL.RequestURI()},nil
	}
}

func buildProjectClient(c ProjectConfig,path,capability string)(*sdk.APIClient,error) {
	if c.Config == (Config{}) && c.Audience == "" && c.Issuer == "" && c.Subject == "" { return nil,nil }
	origin,err := url.Parse(c.Origin)
	if err != nil || origin.Hostname() == "" || origin.User != nil || origin.RawQuery != "" ||
		origin.ForceQuery || origin.Fragment != "" || origin.RawPath != "" ||
		(origin.Path != "" && origin.Path != "/") ||
		(origin.Scheme != "https" && !(origin.Scheme == "http" && (origin.Hostname()=="127.0.0.1" || origin.Hostname()=="::1"))) {
		return nil,errors.New("invalid project activity origin")
	}
	key,err := base64.RawURLEncoding.DecodeString(c.PrivateKey)
	if err != nil || len(key) != ed25519.PrivateKeySize || !validReceiptID(c.ProjectID) ||
		c.KeyID == "" || c.Audience == "" || c.Issuer == "" || c.Subject == "" {
		return nil,errors.New("invalid project activity credential")
	}
	base := http.DefaultTransport.(*http.Transport).Clone()
	base.Proxy = nil
	client,err := core.NewWorkloadHTTPClient(&core.WorkloadTransport{
		Origin:origin,KeyID:c.KeyID,Issuer:c.Issuer,Subject:c.Subject,Audience:c.Audience,PrivateKey:ed25519.PrivateKey(key),
		Base:base,Policy:projectPolicy(c.ProjectID,path,capability),
	})
	if err != nil { return nil,err }
	client.Transport = receiptResponseTransport{base:client.Transport}
	cfg := sdk.NewConfiguration()
	cfg.Servers = sdk.ServerConfigurations{{URL:strings.TrimRight(origin.String(),"/")}}
	cfg.HTTPClient = client
	return sdk.NewAPIClient(cfg),nil
}

func New(c ProjectConfig)(Publisher,error) {
	api,err := buildProjectClient(c,projectPath(c.ProjectID),"audit.project-activity.write")
	if err != nil || api == nil { return nil,err }
	return func(ctx context.Context,a Activity)(int,error) {
		body := sdk.ProjectActivityInput{EventId:a.EventID,ActorId:a.ActorID,ResourceId:a.ResourceID,Operation:a.Operation,OccurredAt:a.OccurredAt,CorrelationId:a.CorrelationID}
		resp,err := api.DefaultAPI.RecordProjectActivity(ctx,c.ProjectID).ProjectActivityInput(body).Execute()
		if resp == nil { return 0,errors.New("audit unavailable") }
		if resp.Body != nil { defer resp.Body.Close() }
		if resp.StatusCode == http.StatusNoContent && err != nil { return 0,errors.New("invalid audit acknowledgment") }
		return resp.StatusCode,nil
	},nil
}
