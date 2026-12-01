package config

import (
	coresearch "grovehub/libs/core/search"
	"grovehub/services/audit/internal/app/constants/data/fields"
	queries "grovehub/services/audit/internal/app/repository/activity/constants/query"
)

// Search metadata only: never search raw payload, digest or tenant identifier.
var SearchConfig = coresearch.Config{
	SearchExpression: queries.SearchExpression,
	CursorExpression: queries.AuditIDColumn,
	ScalarFields: map[string]coresearch.ScalarField{
		fields.AuditID:           {Expression: queries.AuditIDColumn + queries.CastText},
		fields.AssetID:           {Expression: queries.AssetIDColumn + queries.CastText},
		fields.ActorID:           {Expression: queries.ActorIDColumn + queries.CastText},
		fields.PersonID:          {Expression: queries.PersonIDColumn + queries.CastText},
		fields.SubjectAccountID:  {Expression: queries.SubjectAccountIDColumn + queries.CastText},
		fields.OccurrenceID:      {Expression: queries.OccurrenceIDColumn + queries.CastText},
		fields.AssetType:         {Expression: queries.AssetTypeColumn},
		fields.AuditType:         {Expression: queries.AuditTypeColumn},
		fields.Operation:         {Expression: queries.OperationColumn},
		fields.Source:            {Expression: queries.SourceColumn},
		fields.OccurredAt:        {Expression: queries.OccurredAtColumn, Cast: queries.CastTimestamp},
		fields.IngestedAt:        {Expression: queries.IngestedAtColumn, Cast: queries.CastTimestamp},
	},
	SortFields: map[string]coresearch.SortField{
		fields.AuditID:           {Expression: queries.AuditIDColumn, Cast: queries.CastUUID},
		fields.OccurredAt:        {Expression: queries.OccurredAtColumn, Cast: queries.CastTimestamp},
		fields.IngestedAt:        {Expression: queries.IngestedAtColumn, Cast: queries.CastTimestamp},
		fields.AssetType:         {Expression: queries.AssetTypeColumn, Cast: queries.CastText},
		fields.AuditType:         {Expression: queries.AuditTypeColumn, Cast: queries.CastText},
		fields.Operation:         {Expression: queries.OperationColumn, Cast: queries.CastText},
		fields.Source:            {Expression: queries.SourceColumn, Cast: queries.CastText},
	},
}
