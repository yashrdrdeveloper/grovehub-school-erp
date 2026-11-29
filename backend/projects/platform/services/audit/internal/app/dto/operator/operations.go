package operator

import (
	"grovehub/libs/core/request"
	"grovehub/services/audit/internal/app/dto/producer"
)

type WriteRequest struct {
	request.Request
	RequestBody producer.OperatorActivity
}

type SearchRequest struct {
	request.Request
	RequestBody SearchInput
}
