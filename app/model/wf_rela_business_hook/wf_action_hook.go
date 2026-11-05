package wf_rela_business_hook

import (
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"

	"gorm.io/gorm"
)

// HandlerWfActionRelaBusinessLogic 当流程提交、退回时，可以根据流程所在节点等条件更新业务表单数据
// 当流程操作动作处理完毕以后，会调用该函数处理，开发者可以继续处理业务数据
func HandlerWfActionRelaBusinessLogic(db *gorm.DB, wfParams data_type.ApproveActionParams) {
	// 如果是开始节点，那么将审批流程编号会写到业务表单中
	if wfParams.ApproveAction.WfNodeType == "custom-start" {
		switch wfParams.ApproveAction.PageCode {
		case "LeaveRequestForm":
			sql := `
			UPDATE  tb_leave_request_wf   SET   approve_no=?,wf_commit_user_id=?,wf_commit_user_info=?,wf_is_started=1,updated_at=now() WHERE  id=? and  approve_no=''
			`
			_ = db.Exec(sql, wfParams.ApproveAction.WfApproveNo,
				wfParams.ApproveAction.WfCommitUserId, wfParams.ApproveAction.WfCommitUserInfo,
				wfParams.ApproveAction.FormIdUuid)
		case "PurchaseContractForm":
			sql := `
			UPDATE  tb_purchase_contract   SET   approve_no=?,wf_commit_user_id=?,wf_commit_user_info=?,wf_is_started=1,updated_at=now() WHERE  id=? and  approve_no=''
			`
			_ = db.Exec(sql, wfParams.ApproveAction.WfApproveNo,
				wfParams.ApproveAction.WfCommitUserId, wfParams.ApproveAction.WfCommitUserInfo,
				wfParams.ApproveAction.FormIdUuid)
		// 其他审批流程一次添加匹配规则即可
		default:

		}
	}
}
