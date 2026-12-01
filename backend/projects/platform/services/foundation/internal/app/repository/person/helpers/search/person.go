package search

import (
	coresearch "grovehub/libs/core/search"
	"grovehub/services/foundation/internal/app/constants/searchfield"
	"grovehub/services/foundation/internal/app/entity"
	"grovehub/services/foundation/internal/app/repository/person/constants/query"
)

/**
 * PersonConfig defines the trusted search columns, relation filters and cursor
 * expressions for Foundation Person. All user-supplied fields are allowlisted
 * through these maps before SQL execution.
 */
var PersonConfig = coresearch.Config{
	SearchExpression: query.SearchDetailsExpression,
	CursorExpression: query.CursorExpression,
	ScalarFields: map[string]coresearch.ScalarField{
		searchfield.GID: {Expression: query.GIDTextExpression},
		searchfield.FirstName: {Expression: query.FirstNameExpression},
		searchfield.MiddleName: {Expression: query.MiddleNameExpression},
		searchfield.LastName: {Expression: query.LastNameExpression},
		searchfield.Status: {Expression: query.StatusExpression},
		searchfield.CreatedAt: {Expression: query.CreatedAtExpression, Cast: "::timestamptz"},
		searchfield.UpdatedAt: {Expression: query.UpdatedAtExpression, Cast: "::timestamptz"},
	},
	RelationFields: map[string]coresearch.RelationField{
		searchfield.Email: contactSearchField(entity.ContactTypeEmail),
		searchfield.Phone: contactSearchField(entity.ContactTypePhone),
		searchfield.PrimaryEmail: contactSearchField(entity.ContactTypeEmail, coresearch.FixedCondition{Expression: query.PrimaryContactCondition, Value: true}),
		searchfield.PrimaryPhone: contactSearchField(entity.ContactTypePhone, coresearch.FixedCondition{Expression: query.PrimaryContactCondition, Value: true}),
		searchfield.VerifiedEmail: contactSearchField(entity.ContactTypeEmail, coresearch.FixedCondition{Expression: query.VerifiedContactCondition, Value: true}),
		searchfield.VerifiedPhone: contactSearchField(entity.ContactTypePhone, coresearch.FixedCondition{Expression: query.VerifiedContactCondition, Value: true}),
	},
	SortFields: map[string]coresearch.SortField{
		searchfield.GID: {Expression: query.CursorExpression, Cast: "::uuid"},
		searchfield.FirstName: {Expression: query.FirstNameExpression, Cast: "::text"},
		searchfield.LastName: {Expression: query.LastNameExpression, Cast: "::text"},
		searchfield.CreatedAt: {Expression: query.CreatedAtExpression, Cast: "::timestamptz"},
		searchfield.UpdatedAt: {Expression: query.UpdatedAtExpression, Cast: "::timestamptz"},
	},
}

/** contactSearchField builds the trusted contact-relation predicate for Person searches. */
func contactSearchField(contactType entity.ContactType, conditions ...coresearch.FixedCondition) coresearch.RelationField {
	return coresearch.RelationField{
		Table:           entity.Contact{}.TableName(),
		Alias:           query.ContactAlias,
		ParentCondition: query.ContactParentCondition,
		ValueExpression: query.ContactValueExpression,
		FixedConditions: append(
			[]coresearch.FixedCondition{{Expression: query.ContactTypeCondition, Value: contactType}},
			conditions...,
		),
	}
}
