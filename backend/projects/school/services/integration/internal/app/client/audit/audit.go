package audit

import (
	"context"

	auditactivity "grovehub/services/audit/client/activity/dto"
	auditproject "grovehub/services/audit/client/projectactivity/dto"
	auditreceipt "grovehub/services/audit/client/receipt/dto"
)

// @Client auditClient
type Client interface {
	// @RequestLine POST /restricted/integration/audit/search
	SearchActivity(ctx context.Context, input auditactivity.SearchRequest) (auditactivity.Page, error)
	// @RequestLine POST /restricted/integration/audit/projects/{projectId}/activities
	WriteProjectActivity(ctx context.Context, input auditproject.WriteRequest) (auditproject.Empty, error)
	// @RequestLine POST /restricted/integration/audit/projects/{projectId}/activities/search
	SearchProjectActivities(ctx context.Context, input auditproject.SearchRequest) (auditproject.SearchPage, error)
	// @RequestLine POST /restricted/integration/audit/projects/{projectId}/tenants/{tenantId}/mutation-receipts
	WriteReceipt(ctx context.Context, input auditreceipt.WriteRequest) (auditreceipt.Empty, error)
	// @RequestLine GET /restricted/integration/audit/projects/{projectId}/tenants/{tenantId}/mutation-receipts/{executionId}
	GetReceipt(ctx context.Context, input auditreceipt.GetRequest) (auditreceipt.Response, error)
	// @RequestLine POST /restricted/integration/audit/projects/{projectId}/tenants/{tenantId}/mutation-receipts/search
	SearchReceipts(ctx context.Context, input auditreceipt.SearchRequest) (auditreceipt.SearchPage, error)
}
