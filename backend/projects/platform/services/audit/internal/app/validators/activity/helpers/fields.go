package helpers

import (
	coresearch "grovehub/libs/core/search"
	"grovehub/services/audit/internal/app/constants/data/fields"
)

func sortFields() map[string]coresearch.CursorValueValidator {
	return map[string]coresearch.CursorValueValidator{
		fields.OccurredAt: coresearch.ValidateTimeCursor,
		fields.IngestedAt: coresearch.ValidateTimeCursor,
		fields.AuditID:    ValidateID,
		fields.AssetType:  coresearch.ValidateNonEmptyCursor,
		fields.Operation:  coresearch.ValidateNonEmptyCursor,
		fields.Source:     coresearch.ValidateNonEmptyCursor,
		fields.AuditType:  coresearch.ValidateNonEmptyCursor,
	}
}

func filterFields() map[string]coresearch.FieldSpec {
	fields := map[string]coresearch.FieldSpec{}

	for _, field := range []string{fields.AuditID, fields.AssetID, fields.ActorID, fields.PersonID, fields.SubjectAccountID, fields.OccurrenceID} {
		fields[field] = coresearch.FieldSpec{Operators: coresearch.EqualityOperators(), Normalizer: NormalizeID}
	}
	for _, field := range []string{fields.AssetType, fields.AuditType, fields.Source, fields.Operation} {
		fields[field] = coresearch.FieldSpec{Operators: coresearch.TextOperators(), Normalizer: NormalizeText}
	}
	for _, field := range []string{fields.OccurredAt, fields.IngestedAt} {
		fields[field] = coresearch.FieldSpec{Operators: coresearch.TimeOperators(), Normalizer: NormalizeTime}
	}

	return fields
}
