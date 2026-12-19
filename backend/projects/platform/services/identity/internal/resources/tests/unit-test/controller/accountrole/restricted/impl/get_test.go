package impl_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	controller "grovehub/services/identity/internal/app/controller/accountrole/restricted/impl"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	mappercontract "grovehub/services/identity/internal/app/mappers/accountrole"
	repository "grovehub/services/identity/internal/app/repository/accountrole"
	servicecontract "grovehub/services/identity/internal/app/services/accountrole"
)

type failingService struct {
	servicecontract.Service
	err error
}

func (service failingService) Get(context.Context, string) (repository.Assignment, error) {
	return repository.Assignment{}, service.err
}

type countingMapper struct {
	mappercontract.Mapper
	calls int
}

func (mapper *countingMapper) ToAssignment(repository.Assignment) dto.Assignment {
	mapper.calls++
	return dto.Assignment{}
}

func TestGetDoesNotMapFailedServiceResult(t *testing.T) {
	mapper := &countingMapper{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /identity/protected/account-roles/{accountId}", controller.New(failingService{err: errors.New("failure")}, mapper).Get)
	request := httptest.NewRequest(http.MethodGet, "/identity/protected/account-roles/account-1", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body=%s", response.Code, response.Body.String())
	}
	if mapper.calls != 0 {
		t.Fatalf("mapper called %d times on failed service result", mapper.calls)
	}
}
