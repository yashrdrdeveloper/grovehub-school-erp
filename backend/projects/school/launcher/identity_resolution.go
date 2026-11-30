package launcher

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/internal/platformhttp"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
)

const resolutionPath = "/identity/restricted/auth/session/resolve"

func resolveAccessTenant(ctx context.Context, client *http.Client, origin *url.URL, proof string) (string, error) {
	if ctx == nil || ctx.Err() != nil || client == nil || origin == nil || proof == "" {
		return "", core.ErrWorkloadDenied
	}
	target := origin.ResolveReference(&url.URL{Path: resolutionPath})
	req, err := http.NewRequestWithContext(platformhttp.WithIdentityProof(ctx, proof), http.MethodPost, target.String(), nil)
	if err != nil {
		return "", core.ErrWorkloadDenied
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("session resolution unavailable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
		return "", core.ErrWorkloadDenied
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("session resolution unavailable: HTTP %d", resp.StatusCode)
	}
	const limit = 256
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(body) > limit {
		return "", fmt.Errorf("invalid session resolution response")
	}
	var result struct {
		TenantID string `json:"tenantId"`
	}
	if json.Unmarshal(body, &result) != nil || utils.ValidateUUID(result.TenantID) != nil {
		return "", fmt.Errorf("invalid session resolution target")
	}
	return result.TenantID, nil
}
