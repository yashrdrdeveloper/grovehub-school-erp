package impl

import (
	"context"
	"net/http"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/controller/projectcatalog/restricted"
	"grovehub/services/identity/internal/app/controller/projectcatalog/restricted/helpers"
	dto "grovehub/services/identity/internal/app/dto/projectcatalog"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
)

func (controller *Controller) Activate(writer http.ResponseWriter, request *http.Request) {
	helpers.Run[dto.ActivateRequest, projectcatalog.ActivationResult](
		writer, request, projectcatalog.ActivationPath, projectcatalog.ActivationCapability,
		controller.validator, controller.lifecycle,
		func(owner string) coreannotation.ValidationRules[dto.ActivateRequest] {
			return coreannotation.ValidationRules[dto.ActivateRequest]{Normalize: func(input dto.ActivateRequest) (dto.ActivateRequest, error) {
				validated, err := coreannotation.Process(projectcatalogvalidator.ActivationInput{ProjectID: owner, Request: input.RequestBody}, controller.validator.ActivationRules())
				input.RequestBody = validated.Request
				return input, err
			}}
		},
		func(ctx context.Context, input dto.ActivateRequest) (projectcatalog.ActivationResult, error) {
			return controller.lifecycle.Activate(ctx, input.RequestBody)
		},
	)
}

func (controller *Controller) Provision(writer http.ResponseWriter, request *http.Request) {
	helpers.Run[dto.ProvisionRequest, projectcatalog.ProvisionResult](
		writer, request, projectcatalog.ProvisionPath, projectcatalog.ProvisionCapability,
		controller.validator, controller.provisioner,
		func(owner string) coreannotation.ValidationRules[dto.ProvisionRequest] {
			return coreannotation.ValidationRules[dto.ProvisionRequest]{Normalize: func(input dto.ProvisionRequest) (dto.ProvisionRequest, error) {
				validated, err := coreannotation.Process(projectcatalogvalidator.ProvisionInput{ProjectID: owner, Request: input.RequestBody}, controller.validator.ProvisionRules())
				input.RequestBody = validated.Request
				return input, err
			}}
		},
		func(ctx context.Context, input dto.ProvisionRequest) (projectcatalog.ProvisionResult, error) {
			return controller.provisioner.Provision(ctx, input.RequestBody)
		},
	)
}

type Controller struct {
	catalog     projectcatalog.Client
	lifecycle   projectcatalog.Lifecycle
	provisioner projectcatalog.Provisioner
	validator   projectcatalogvalidator.Validator
}

var _ restricted.ProjectCatalogController = (*Controller)(nil)

func New(
	catalog projectcatalog.Client,
	lifecycle projectcatalog.Lifecycle,
	provisioner projectcatalog.Provisioner,
	validator projectcatalogvalidator.Validator,
) restricted.ProjectCatalogController {
	return &Controller{catalog: catalog, lifecycle: lifecycle, provisioner: provisioner, validator: validator}
}

func (controller *Controller) Register(writer http.ResponseWriter, request *http.Request) {
	helpers.Run[dto.RegisterRequest, projectcatalog.Result](
		writer, request, projectcatalog.Path, projectcatalog.Capability,
		controller.validator, controller.catalog,
		func(owner string) coreannotation.ValidationRules[dto.RegisterRequest] {
			return coreannotation.ValidationRules[dto.RegisterRequest]{Normalize: func(input dto.RegisterRequest) (dto.RegisterRequest, error) {
				validated, err := coreannotation.Process(projectcatalogvalidator.BatchInput{ProjectID: owner, Request: input.RequestBody}, controller.validator.BatchRules())
				input.RequestBody = validated.Request
				return input, err
			}}
		},
		func(ctx context.Context, input dto.RegisterRequest) (projectcatalog.Result, error) {
			return controller.catalog.Register(ctx, input.RequestBody)
		},
	)
}

func (controller *Controller) SetEntitlement(writer http.ResponseWriter, request *http.Request) {
	helpers.Run[dto.EntitlementRequest, projectcatalog.EntitlementResult](
		writer, request, projectcatalog.EntitlementPath, projectcatalog.EntitlementCapability,
		controller.validator, controller.lifecycle,
		func(owner string) coreannotation.ValidationRules[dto.EntitlementRequest] {
			return coreannotation.ValidationRules[dto.EntitlementRequest]{Normalize: func(input dto.EntitlementRequest) (dto.EntitlementRequest, error) {
				validated, err := coreannotation.Process(projectcatalogvalidator.EntitlementInput{ProjectID: owner, Request: input.RequestBody}, controller.validator.EntitlementRules())
				input.RequestBody = validated.Request
				return input, err
			}}
		},
		func(ctx context.Context, input dto.EntitlementRequest) (projectcatalog.EntitlementResult, error) {
			return controller.lifecycle.SetEntitlement(ctx, input.RequestBody)
		},
	)
}
