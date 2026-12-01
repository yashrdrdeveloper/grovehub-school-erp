package search

import (
	coresearch "grovehub/libs/core/search"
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
		"gid":        {Expression: query.GIDTextExpression},
		"firstName":  {Expression: query.FirstNameExpression},
		"middleName": {Expression: query.MiddleNameExpression},
		"lastName":   {Expression: query.LastNameExpression},
		"status":     {Expression: query.StatusExpression},
		"createdAt":  {Expression: query.CreatedAtExpression, Cast: "::timestamptz"},
		"updatedAt":  {Expression: query.UpdatedAtExpression, Cast: "::timestamptz"},
	},
	RelationFields: map[string]coresearch.RelationField{
		"contacts.email":         contactSearchField(entity.ContactTypeEmail),
		"contacts.phone":         contactSearchField(entity.ContactTypePhone),
		"contacts.primaryEmail":  contactSearchField(entity.ContactTypeEmail, coresearch.FixedCondition{Expression: query.PrimaryContactCondition, Value: true}),
		"contacts.primaryPhone":  contactSearchField(entity.ContactTypePhone, coresearch.FixedCondition{Expression: query.PrimaryContactCondition, Value: true}),
		"contacts.verifiedEmail": contactSearchField(entity.ContactTypeEmail, coresearch.FixedCondition{Expression: query.VerifiedContactCondition, Value: true}),
		"contacts.verifiedPhone": contactSearchField(entity.ContactTypePhone, coresearch.FixedCondition{Expression: query.VerifiedContactCondition, Value: true}),
	},
	SortFields: map[string]coresearch.SortField{
		"gid":       {Expression: query.CursorExpression, Cast: "::uuid"},
		"firstName": {Expression: query.FirstNameExpression, Cast: "::text"},
		"lastName":  {Expression: query.LastNameExpression, Cast: "::text"},
		"createdAt": {Expression: query.CreatedAtExpression, Cast: "::timestamptz"},
		"updatedAt": {Expression: query.UpdatedAtExpression, Cast: "::timestamptz"},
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
