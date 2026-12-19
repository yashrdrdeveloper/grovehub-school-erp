// Package project defines School Registry project use cases.
package project

import (
	"context"

	projectdto "grovehub/services/registry/client/project/dto"
)

type Service interface {
	Get(context.Context, projectdto.GetRequest) (projectdto.Response, error)
	ChangeStatus(context.Context, projectdto.StatusRequest) (projectdto.Response, error)
}
