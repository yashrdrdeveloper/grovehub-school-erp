package impl_test

import (
	"net/http"

	"github.com/onsi/ginkgo/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"

	coresearch "grovehub/libs/core/search"
	httphelpers "grovehub/libs/core/tests/helpers/http"
	controller "grovehub/services/foundation/internal/app/controller/person/restricted"
	controllerimpl "grovehub/services/foundation/internal/app/controller/person/restricted/impl"
	dto "grovehub/services/foundation/internal/app/dto/person"
	validatorimpl "grovehub/services/foundation/internal/app/validators/person/impl"
	ids "grovehub/services/foundation/internal/resources/tests/constants/person"
	fixtures "grovehub/services/foundation/internal/resources/tests/helpers/person"
	personmocks "grovehub/services/foundation/internal/resources/tests/mocks/person"
)

var service *personmocks.MockPersonService
var handler controller.PersonController
var fixedGID string

// @BeforeAll
func setupSuite() { fixedGID = ids.GID }

// @BeforeEach
func setupSpec() {
	service = personmocks.NewMockPersonService(gomock.NewController(ginkgo.GinkgoT()))
	handler = controllerimpl.NewPersonController(service, validatorimpl.NewPersonValidator())
}

// @Testing suite=FoundationPersonController
func ControllerSpecs() {
	Describe("Person restricted HTTP controller", func() {
		It("creates a person using a mocked domain service", func() {
			service.EXPECT().Create(gomock.Any(), gomock.Any()).Return(fixtures.Response(), true, nil)
			body := []byte(`{"firstName":"Asha","lastName":"Shah","contacts":{"emails":[{"value":"person@example.com","isPrimary":true}]}}`)
			request, rec := httphelpers.Request(http.MethodPost, "/foundation/restricted/persons", body)
			handler.Create(rec, request)
			Expect(rec.Code).To(Equal(http.StatusCreated))
			Expect(rec.Body.String()).To(ContainSubstring(fixedGID))
		})
		It("returns a mocked person by valid GID", func() {
			service.EXPECT().GetByGID(gomock.Any(), gomock.Any()).Return(fixtures.Response(), nil)
			request, rec := httphelpers.Request(http.MethodGet, "/foundation/restricted/persons/"+ids.GID, nil)
			request.SetPathValue("gid", ids.GID)
			handler.GetByGID(rec, request)
			Expect(rec.Code).To(Equal(http.StatusOK))
			Expect(rec.Body.String()).To(ContainSubstring(ids.GID))
		})
		It("updates a person through the same request pipeline", func() {
			service.EXPECT().Update(gomock.Any(), gomock.Any()).Return(fixtures.Response(), nil)
			request, rec := httphelpers.Request(http.MethodPatch, "/foundation/restricted/persons/"+ids.GID, []byte(`{"firstName":"Asha"}`))
			request.SetPathValue("gid", ids.GID)
			handler.Update(rec, request)
			Expect(rec.Code).To(Equal(http.StatusOK))
		})
		It("searches people without any external database", func() {
			service.EXPECT().Search(gomock.Any(), gomock.Any()).Return(coresearch.Result[dto.Person]{Items: []dto.Person{fixtures.Response()}}, nil)
			request, rec := httphelpers.Request(http.MethodPost, "/foundation/restricted/persons/search", []byte(`{}`))
			handler.Search(rec, request)
			Expect(rec.Code).To(Equal(http.StatusOK))
			Expect(rec.Body.String()).To(ContainSubstring(ids.GID))
		})
		It("deactivates a person with a mocked service", func() {
			service.EXPECT().Deactivate(gomock.Any(), gomock.Any()).Return(fixtures.Response(), nil)
			request, rec := httphelpers.Request(http.MethodPatch, "/foundation/restricted/persons/"+ids.GID+"/deactivate", nil)
			request.SetPathValue("gid", ids.GID)
			handler.Deactivate(rec, request)
			Expect(rec.Code).To(Equal(http.StatusOK))
		})
		It("rejects invalid route identifiers without invoking the service", func() {
			request, rec := httphelpers.Request(http.MethodGet, "/foundation/restricted/persons/bad", nil)
			request.SetPathValue("gid", "bad")
			handler.GetByGID(rec, request)
			Expect(rec.Code).To(Equal(http.StatusBadRequest))
		})
		It("rejects unexpected bodies on path-only requests as client errors", func() {
			for _, testCase := range []struct {
				method  string
				path    string
				handler func(http.ResponseWriter, *http.Request)
			}{
				{http.MethodGet, "/foundation/restricted/persons/" + ids.GID, handler.GetByGID},
				{http.MethodPatch, "/foundation/restricted/persons/" + ids.GID + "/deactivate", handler.Deactivate},
			} {
				request, rec := httphelpers.Request(testCase.method, testCase.path, []byte(`{"unexpected":true}`))
				request.SetPathValue("gid", ids.GID)
				testCase.handler(rec, request)
				Expect(rec.Code).To(Equal(http.StatusBadRequest), testCase.path)
			}
		})
		It("rejects malformed create JSON without invoking the service", func() {
			request, rec := httphelpers.Request(http.MethodPost, "/foundation/restricted/persons", []byte(`{"firstName":`))
			handler.Create(rec, request)
			Expect(rec.Code).To(Equal(http.StatusBadRequest))
		})
	})
}
