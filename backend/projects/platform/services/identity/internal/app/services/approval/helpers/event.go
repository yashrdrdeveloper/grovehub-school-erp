package helpers

import (
	"grovehub/libs/core/utils"
	approvalconstants "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
)

func EventOperation(before, after entity.ApprovalRequest) string {
	operation := string(after.Status)
	if utils.IsEqual(before.Status, approvalconstants.Pending) && (utils.IsEqual(after.Status, approvalconstants.Pending) || utils.IsEqual(after.Status, approvalconstants.Approved)) {
		return string(approvalconstants.Approve)
	}
	if utils.IsEqual(after.Status, approvalconstants.Rejected) {
		return string(approvalconstants.Reject)
	}
	return operation
}
