package impl

import (
	"context"

	platformaudit "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/audit"
	auditservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/audit"
	auditactivity "grovehub/services/audit/client/activity/dto"
	auditproject "grovehub/services/audit/client/projectactivity/dto"
	auditreceipt "grovehub/services/audit/client/receipt/dto"
)

type service struct {
	platform  platformaudit.Adapter
	projectID string
}

var _ auditservice.Service = (*service)(nil)

func New(platform platformaudit.Adapter, projectID string) auditservice.Service {
	return &service{platform: platform, projectID: projectID}
}

func (s *service) SearchActivity(ctx context.Context, input auditactivity.SearchRequest) (auditactivity.Page, error) {
	return s.platform.SearchActivity(ctx, input)
}

func (s *service) WriteProjectActivity(ctx context.Context, input auditproject.WriteRequest) (auditproject.Empty, error) {
	input.Params.ProjectID = s.projectID
	return s.platform.WriteProjectActivity(ctx, input)
}

func (s *service) SearchProjectActivities(ctx context.Context, input auditproject.SearchRequest) (auditproject.SearchPage, error) {
	input.Params.ProjectID = s.projectID
	return s.platform.SearchProjectActivities(ctx, input)
}

func (s *service) WriteReceipt(ctx context.Context, input auditreceipt.WriteRequest) (auditreceipt.Empty, error) {
	input.Params.ProjectID = s.projectID
	return s.platform.WriteReceipt(ctx, input)
}

func (s *service) GetReceipt(ctx context.Context, input auditreceipt.GetRequest) (auditreceipt.Response, error) {
	input.Params.ProjectID = s.projectID
	return s.platform.GetReceipt(ctx, input)
}

func (s *service) SearchReceipts(ctx context.Context, input auditreceipt.SearchRequest) (auditreceipt.SearchPage, error) {
	input.Params.ProjectID = s.projectID
	return s.platform.SearchReceipts(ctx, input)
}
