package operator

import "grovehub/services/audit/internal/app/dto/producer"

type SearchPage struct {
	Records []producer.OperatorActivity `json:"records"`
	PageNumber int `json:"pageNumber"`
	RowSize int `json:"rowSize"`
	HasMore bool `json:"hasMore"`
}
