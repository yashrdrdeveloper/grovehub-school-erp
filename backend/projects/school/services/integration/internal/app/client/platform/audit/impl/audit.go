package impl

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	platformaudit "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/audit"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/audit/constants"
	platformhttp "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/helpers"
	auditactivity "grovehub/services/audit/client/activity/dto"
	auditproject "grovehub/services/audit/client/projectactivity/dto"
	auditreceipt "grovehub/services/audit/client/receipt/dto"
)

type client struct {
	baseURL string
	http    *http.Client
}

var _ platformaudit.Client = (*client)(nil)

func New(baseURL string, httpClient *http.Client) (platformaudit.Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" || httpClient == nil {
		return nil, constants.ErrConfigurationRequired
	}
	return &client{baseURL: baseURL, http: httpClient}, nil
}

func (c *client) SearchActivity(ctx context.Context, input auditactivity.SearchRequest) (auditactivity.Page, error) {
	return platformhttp.Call[auditactivity.Page](ctx, c.http, c.baseURL, http.MethodPost, constants.ActivitySearchPath, input.RequestBody)
}

func (c *client) WriteProjectActivity(ctx context.Context, input auditproject.WriteRequest) (auditproject.Empty, error) {
	path := fmt.Sprintf(constants.ProjectActivitiesPath, url.PathEscape(input.Params.ProjectID))
	return platformhttp.Call[auditproject.Empty](ctx, c.http, c.baseURL, http.MethodPost, path, input.RequestBody)
}

func (c *client) SearchProjectActivities(ctx context.Context, input auditproject.SearchRequest) (auditproject.SearchPage, error) {
	path := fmt.Sprintf(constants.ProjectActivitySearchPath, url.PathEscape(input.Params.ProjectID))
	return platformhttp.Call[auditproject.SearchPage](ctx, c.http, c.baseURL, http.MethodPost, path, input.RequestBody)
}

func (c *client) WriteReceipt(ctx context.Context, input auditreceipt.WriteRequest) (auditreceipt.Empty, error) {
	path := receiptPath(constants.MutationReceiptsPath, input.Params.ProjectID, input.Params.TenantID)
	return platformhttp.Call[auditreceipt.Empty](ctx, c.http, c.baseURL, http.MethodPost, path, input.RequestBody)
}

func (c *client) GetReceipt(ctx context.Context, input auditreceipt.GetRequest) (auditreceipt.Response, error) {
	path := receiptPath(constants.MutationReceiptPath, input.Params.ProjectID, input.Params.TenantID, input.Params.ExecutionID)
	return platformhttp.Call[auditreceipt.Response](ctx, c.http, c.baseURL, http.MethodGet, path, nil)
}

func (c *client) SearchReceipts(ctx context.Context, input auditreceipt.SearchRequest) (auditreceipt.SearchPage, error) {
	path := receiptPath(constants.MutationReceiptSearchPath, input.Params.ProjectID, input.Params.TenantID)
	return platformhttp.Call[auditreceipt.SearchPage](ctx, c.http, c.baseURL, http.MethodPost, path, input.RequestBody)
}

func receiptPath(pattern string, values ...string) string {
	for index := range values {
		values[index] = url.PathEscape(values[index])
	}
	return fmt.Sprintf(pattern, stringValues(values)...)
}

func stringValues(values []string) []any {
	result := make([]any, len(values))
	for index, value := range values {
		result[index] = value
	}
	return result
}
