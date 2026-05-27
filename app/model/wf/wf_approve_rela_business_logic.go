package wf

import (
	"errors"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
)

// 流程审批中，如果需要操作业务相关的表，统一在这里处理

// 流程终止
func (w *WfApproveActionModel) AbortApprove(wfApproveCurStepId int, formIduUuid, pageCode string) (err error) {
	sql := ""
	switch pageCode {
	case "budgetCreateEditForm":
		sql = `
		UPDATE  tb_budget_fill   SET   status=999,updated_at=now() WHERE  uuid=?
		`
		if err = w.Exec(sql, formIduUuid).Error; err != nil {
			return errors.New("流程终止失败,请联系管理员")
		}
		sql = `
		UPDATE   tb_wf_approve_step_current  SET  status=999, remark='流程被终止',  updated_at=NOW() WHERE   id=?
		`
		if err = w.Exec(sql, wfApproveCurStepId).Error; err != nil {
			return errors.New("流程终止失败,请联系管理员")
		}
	// 其他审批流程一次添加匹配规则即可

	default:
		return errors.New("pageCode 不存在,请检查表单是否绑定流程模板以及模板是否发布。")
	}

	return nil
}

// 流程审批时，除了流程本身的审批之外，还有在审批之外需要操作周边的业务表
// 开发者可以在这里根据提交的业务表单数据，对相关的业务表进行操作
// 请确保这里执行结果不会纳入流程执行结果判断，请确保代码执行稳定、不出错
func (w *WfApproveActionModel) handlerBusinessLogic(wfParams data_type.ApproveActionParams) {
	// 如果是开始节点，那么将审批流程编号会写到业务表单中
	if wfParams.ApproveAction.WfNodeType == "custom-start" {
		switch wfParams.ApproveAction.PageCode {
		case "LeaveRequestForm":
			sql := `
			UPDATE  tb_leave_request_wf   SET   approve_no=?,wf_is_started=1,updated_at=now() WHERE  id=?
			`
			_ = w.Exec(sql, wfParams.ApproveAction.WfApproveNo, wfParams.ApproveAction.FormIdUuid)
		// 其他审批流程一次添加匹配规则即可
		default:

		}
	}
}
