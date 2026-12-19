package impl

import (
	"context"

	registryadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/adapters/integration/registry"
	projectservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/services/registry/project"
	projectdto "grovehub/services/registry/client/project/dto"
)

type service struct {
	registry  registryadapter.Adapter
	projectID string
}

var _ projectservice.Service = (*service)(nil)

func New(registry registryadapter.Adapter, projectID string) projectservice.Service {
	return &service{registry: registry, projectID: projectID}
}

func (s *service) Get(ctx context.Context, input projectdto.GetRequest) (projectdto.Response, error) {
	input.Params.ProjectID = s.projectID
	return s.registry.GetProject(ctx, input)
}

func (s *service) ChangeStatus(ctx context.Context, input projectdto.StatusRequest) (projectdto.Response, error) {
	input.Params.ProjectID = s.projectID
	return s.registry.ChangeProjectStatus(ctx, input)
}
