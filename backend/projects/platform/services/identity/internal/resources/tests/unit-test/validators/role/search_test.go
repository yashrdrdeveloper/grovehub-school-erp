package role_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	coresearch "grovehub/libs/core/search"
	apperrors "grovehub/services/identity/internal/app/constants/error"
	searchfield "grovehub/services/identity/internal/app/constants/search"
	rolevalidator "grovehub/services/identity/internal/app/validators/role/impl"
)

var _ = Describe("NormalizeSearch", func() {
	It("normalizes numbered pages and ordered filters", func() {
		query, err := rolevalidator.NewRoleValidator().NormalizeSearch(coresearch.Request{
			PageInfo: coresearch.PageRequest{PageNumber: 2, RowSize: 10},
			Sort:     []coresearch.Sort{{Field: searchfield.Name, Direction: coresearch.DirectionAscending}, {Field: searchfield.CreatedAt, Direction: coresearch.DirectionDescending}},
			Filters:  []coresearch.Filter{{Field: searchfield.Status, Operator: coresearch.OperatorEquals, Values: []string{"inactive"}}},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(query.Offset).To(Equal(10))
		Expect(query.Limit).To(Equal(10))
		Expect(query.SecondarySorts).To(HaveLen(1))
		Expect(query.Filters[0].Values).To(Equal([]string{"INACTIVE"}))
	})
	It("rejects invalid filters, duplicate sorts and oversized pages", func() {
		for _, request := range []coresearch.Request{
			{Filters: []coresearch.Filter{{Field: searchfield.Personas, Operator: coresearch.OperatorEquals, Values: []string{"invalid-persona"}}}},
			{Sort: []coresearch.Sort{{Field: searchfield.Name, Direction: coresearch.DirectionAscending}, {Field: searchfield.Name, Direction: coresearch.DirectionDescending}}},
			{PageInfo: coresearch.PageRequest{RowSize: 101}},
			{PageInfo: coresearch.PageRequest{Cursor: "bad"}},
		} {
			_, err := rolevalidator.NewRoleValidator().NormalizeSearch(request)
			Expect(err).To(MatchError(apperrors.ErrInvalidRoleSearch))
		}
	})
})
