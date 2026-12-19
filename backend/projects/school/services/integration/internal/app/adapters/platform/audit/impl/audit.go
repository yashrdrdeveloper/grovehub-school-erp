package impl

import (
	"context"
	"net/http"
	"strings"

	auditadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/audit"
	platformhelpers "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/helpers"
	platformaudit "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/audit"
	platformconstants "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/audit/constants"
	platformauditimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/audit/impl"
	coregateway "grovehub/libs/core/gateway"
	auditactivity "grovehub/services/audit/client/activity/dto"
	auditproject "grovehub/services/audit/client/projectactivity/dto"
	auditreceipt "grovehub/services/audit/client/receipt/dto"
)

type adapter struct{ client platformaudit.Client }

var _ auditadapter.Adapter = (*adapter)(nil)

func New(client platformaudit.Client) auditadapter.Adapter { return &adapter{client: client} }

func NewRemote(config platformhelpers.WorkloadConfig) (auditadapter.Adapter, error) {
	projectID := strings.TrimSpace(config.ProjectID)
	if projectID == "" {
		return nil, platformhelpers.ErrProjectIDRequired
	}
	client, err := platformhelpers.NewWorkloadHTTPClient(config, delegatedClaims(projectID))
	if err != nil {
		return nil, err
	}
	remote, err := platformauditimpl.New(config.Origin, client)
	if err != nil {
		return nil, err
	}
	return New(remote), nil
}

func (a *adapter) SearchActivity(ctx context.Context, input auditactivity.SearchRequest) (auditactivity.Page, error) {
	return a.client.SearchActivity(ctx, input)
}

func (a *adapter) WriteProjectActivity(ctx context.Context, input auditproject.WriteRequest) (auditproject.Empty, error) {
	return a.client.WriteProjectActivity(ctx, input)
}

func (a *adapter) SearchProjectActivities(ctx context.Context, input auditproject.SearchRequest) (auditproject.SearchPage, error) {
	return a.client.SearchProjectActivities(ctx, input)
}

func (a *adapter) WriteReceipt(ctx context.Context, input auditreceipt.WriteRequest) (auditreceipt.Empty, error) {
	return a.client.WriteReceipt(ctx, input)
}

func (a *adapter) GetReceipt(ctx context.Context, input auditreceipt.GetRequest) (auditreceipt.Response, error) {
	return a.client.GetReceipt(ctx, input)
}

func (a *adapter) SearchReceipts(ctx context.Context, input auditreceipt.SearchRequest) (auditreceipt.SearchPage, error) {
	return a.client.SearchReceipts(ctx, input)
}

func delegatedClaims(projectID string) platformhelpers.WorkloadPolicy {
	return func(request *http.Request) (coregateway.WorkloadClaims, error) {
		if request == nil || request.URL == nil {
			return coregateway.WorkloadClaims{}, coregateway.ErrWorkloadDenied
		}
		parts := strings.Split(strings.Trim(request.URL.Path, "/"), "/")
		if len(parts) == 3 && parts[0] == "audit" && parts[1] == "restricted" && parts[2] == "search" && request.Method == http.MethodPost {
			return platformhelpers.DelegatedClaims(request.Context(), request, platformconstants.ActivitySearchCapability, platformconstants.TargetScopeTenant, "", "")
		}
		if len(parts) >= 5 && parts[0] == "audit" && parts[1] == "restricted" && parts[2] == "projects" && parts[3] != "" {
			if parts[3] != projectID {
				return coregateway.WorkloadClaims{}, coregateway.ErrWorkloadDenied
			}
			if len(parts) == 5 && parts[4] == "activities" && request.Method == http.MethodPost {
				return platformhelpers.DelegatedClaims(request.Context(), request, platformconstants.ProjectActivityWriteCapability, platformconstants.TargetScopeProject, projectID, "")
			}
			if len(parts) == 6 && parts[4] == "activities" && parts[5] == "search" && request.Method == http.MethodPost {
				return platformhelpers.DelegatedClaims(request.Context(), request, platformconstants.ProjectActivityReadCapability, platformconstants.TargetScopeProject, projectID, "")
			}
			if len(parts) >= 7 && parts[4] == "tenants" && parts[5] != "" && parts[6] == "mutation-receipts" {
				tenantID := parts[5]
				if len(parts) == 7 && request.Method == http.MethodPost {
					return platformhelpers.DelegatedClaims(request.Context(), request, platformconstants.MutationReceiptWriteCapability, platformconstants.TargetScopeTenant, projectID, tenantID)
				}
				if len(parts) == 8 && parts[7] == "search" && request.Method == http.MethodPost {
					return platformhelpers.DelegatedClaims(request.Context(), request, platformconstants.MutationReceiptReadCapability, platformconstants.TargetScopeTenant, projectID, tenantID)
				}
				if len(parts) == 8 && parts[7] != "" && request.Method == http.MethodGet {
					return platformhelpers.DelegatedClaims(request.Context(), request, platformconstants.MutationReceiptReadCapability, platformconstants.TargetScopeTenant, projectID, tenantID)
				}
			}
		}
		return coregateway.WorkloadClaims{}, coregateway.ErrWorkloadDenied
	}
}
