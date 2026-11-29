package impl

import (
	"context"
	"net/http"
	"time"

	corehttp "grovehub/libs/core/http"
	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/request"
	"grovehub/libs/platform/scope"
	definitions "grovehub/services/audit/internal/app/constants/error"
	capability "grovehub/services/audit/internal/app/constants/projectactivity"
	"grovehub/services/audit/internal/app/controller/projectactivity/restricted"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity"
	"grovehub/services/registry/client/authorization"
)

type controller struct { service projectactivity.Service; verifier authorization.Verifier }

func New(service projectactivity.Service,verifier authorization.Verifier) restricted.ProjectActivityController {
	return &controller{service:service,verifier:verifier}
}

func run[Q request.Contract,R any](w http.ResponseWriter,r *http.Request,verifier authorization.Verifier,permission string,config pipeline.StructConfig[Q,R]) {
	ctx,cancel := context.WithTimeout(r.Context(),5*time.Second)
	defer cancel()
	config.Decode = func(r *http.Request,destination any) error {
		r.Body = http.MaxBytesReader(w,r.Body,4096)
		return corehttp.DecodeStrictJSON(r,destination)
	}
	config.StrictQuery = true
	config.InvalidRequestBody = definitions.ProjectActivityInvalid
	config.InvalidParams = definitions.ProjectActivityInvalid
	config.InvalidQuery = definitions.ProjectActivityInvalid
	config.Fallback = definitions.ProjectActivityUnavailable
	authorization.Protect(verifier,authorization.RoutePolicy{Level:scope.Project,ProjectParam:"projectId",Capability:permission},
		http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ pipeline.RunStruct(w,r,config) })).ServeHTTP(w,r.WithContext(ctx))
}

func (c *controller) Write(w http.ResponseWriter,r *http.Request) {
	run(w,r,c.verifier,capability.WriteCapability,pipeline.StructConfig[dto.WriteRequest,pipeline.Empty]{
		Service:func(ctx context.Context,input dto.WriteRequest)(pipeline.Result[pipeline.Empty],error){
			return pipeline.NoContent(),c.service.Write(ctx,input.Params.ProjectID,input.RequestBody)
		},
	})
}
func (c *controller) Search(w http.ResponseWriter,r *http.Request) {
	run(w,r,c.verifier,capability.ReadCapability,pipeline.StructConfig[dto.SearchRequest,dto.SearchPage]{
		Service:func(ctx context.Context,input dto.SearchRequest)(pipeline.Result[dto.SearchPage],error){
			page,err := c.service.Search(ctx,input.Params.ProjectID,input.RequestBody)
			return pipeline.OK(page),err
		},
	})
}
