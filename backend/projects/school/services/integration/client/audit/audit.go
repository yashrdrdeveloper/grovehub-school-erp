// Package audit exposes the School Integration Audit capability to internal services.
package audit

import (
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/audit"
	implementation "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/audit/impl"
	auditactivity "grovehub/services/audit/client/activity/dto"
	auditproject "grovehub/services/audit/client/projectactivity/dto"
	auditreceipt "grovehub/services/audit/client/receipt/dto"
)

type Client = audit.Client

type (
	ActivitySearchRequest        = auditactivity.SearchRequest
	ActivitySearch               = auditactivity.Search
	Activity                     = auditactivity.ActivityResponse
	ActivityPage                 = auditactivity.Page
	ProjectActivityInput         = auditproject.Input
	ProjectActivity              = auditproject.Response
	ProjectActivityParams        = auditproject.Params
	ProjectActivityWriteRequest  = auditproject.WriteRequest
	ProjectActivitySearchInput   = auditproject.SearchInput
	ProjectActivitySearchRequest = auditproject.SearchRequest
	ProjectActivitySearchPage    = auditproject.SearchPage
	MutationReceiptInput         = auditreceipt.Input
	MutationReceipt              = auditreceipt.Response
	MutationReceiptParams        = auditreceipt.Params
	MutationReceiptGetParams     = auditreceipt.GetParams
	MutationReceiptWriteRequest  = auditreceipt.WriteRequest
	MutationReceiptGetRequest    = auditreceipt.GetRequest
	MutationReceiptSearchInput   = auditreceipt.SearchInput
	MutationReceiptSearchRequest = auditreceipt.SearchRequest
	MutationReceiptSearchPage    = auditreceipt.SearchPage
)

var New = implementation.New
