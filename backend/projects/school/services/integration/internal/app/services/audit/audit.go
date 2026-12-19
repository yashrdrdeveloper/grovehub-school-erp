// Package audit defines the School Integration Audit operation.
package audit

import (
	"context"

	auditactivity "grovehub/services/audit/client/activity/dto"
	auditproject "grovehub/services/audit/client/projectactivity/dto"
	auditreceipt "grovehub/services/audit/client/receipt/dto"
)

type Service interface {
	SearchActivity(context.Context, auditactivity.SearchRequest) (auditactivity.Page, error)
	WriteProjectActivity(context.Context, auditproject.WriteRequest) (auditproject.Empty, error)
	SearchProjectActivities(context.Context, auditproject.SearchRequest) (auditproject.SearchPage, error)
	WriteReceipt(context.Context, auditreceipt.WriteRequest) (auditreceipt.Empty, error)
	GetReceipt(context.Context, auditreceipt.GetRequest) (auditreceipt.Response, error)
	SearchReceipts(context.Context, auditreceipt.SearchRequest) (auditreceipt.SearchPage, error)
}
