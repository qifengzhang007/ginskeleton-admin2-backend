package wf

import (
	"errors"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
	"strconv"
)

// 流程审批中，审批逻辑总是和业务逻辑存在无法彻底拆分的数据状态回写
// 很难做到彻底的解耦，因此将审批逻辑需要调用的业务逻辑同意放在该文件，
// 开发者根据每个业务唯一编码 form_page_code匹配相关的业务表，然后根据其他参数更新业务表单数据

// 流程终止 - 业务表状态需要更新
func (w *WfApproveActionModel) AbortApprove(wfApproveCurStepId int, formIdUuid, pageCode string) (err error) {
	sql := ""
	switch pageCode {
	case "LeaveRequestForm":
		tempId, _ := strconv.Atoi(formIdUuid)
		sql = `
		UPDATE  tb_leave_request_wf   SET   status=999,updated_at=now() WHERE  id=?
		`
		if err = w.Exec(sql, tempId).Error; err != nil {
			return errors.New("流程终止失败,请联系管理员")
		}
	case "PurchaseContractForm":
		tempId, _ := strconv.Atoi(formIdUuid)
		sql = `
		UPDATE  tb_purchase_contract   SET   status=999,updated_at=now() WHERE  id=?
		`
		if err = w.Exec(sql, tempId).Error; err != nil {
			return errors.New("流程终止失败,请联系管理员")
		}
	// 其他审批流程一次添加匹配规则即可
	// 如果不需要更新，也需要添加一个case 匹配 formPageCode ，否则一旦被 default 匹配就会触发报错
	// case "LeaveRequestForm":

	default:
		variable.ZapLog.Error("流程终止时,被审批的业务表没有根据 formPageCode 匹配成功，请必须实现终止流程时相关业务表的状态更新逻辑")
		return errors.New("pageCode 不存在,请检查表单是否绑定流程模板以及模板是否发布。")
	}

	// 最后将当前审批节点状态修改为终止
	sql = `
		UPDATE   tb_wf_approve_step_current  SET  status=999, remark='流程被终止',  updated_at=NOW() WHERE   id=?
		`
	if err = w.Exec(sql, wfApproveCurStepId).Error; err != nil {
		return errors.New("流程终止失败,请联系管理员")
	}

	return nil
}

// 流程干预之后，相关的业务表处理逻辑由开发者根据参数匹配，自行决定后续的处理逻辑
// @wfApproveCurStepId 干预跳转的目标审批步骤 tb_wf_approve_step_current.id
// @formIdUuid 业务表单id
// @pageCode 业务表单唯一编码(与流程模板绑定的 page_code 一致)
// @isDeleteHistory 是否删除历史步骤信息：1=删除跳转到的目标步骤之后(不含目标步骤)的所有审批信息
// 注意：流程南北干预后必须需要重新设置业务表单状态字段,才能保证业务表处于审批中。
func (w *WfApproveActionModel) InterventionAterHandBusiness(wfApproveCurStepId int, formIdUuid, pageCode string, isDeleteHistory int) (err error) {
	// 2、按照业务编码匹配业务表单，业务表状态更新交给开发者实现
	sql := ""
	switch pageCode {
	case "LeaveRequestForm":
		sql = `UPDATE  tb_leave_request_wf  set   status =2  WHERE  id =?`
	case "PurchaseContractForm":
		sql = `UPDATE  tb_purchase_contract  set   status =2  WHERE  id =?`
	default:
		variable.ZapLog.Error("流程干预时,被审批的业务表没有根据 pageCode 匹配成功，请必须实现流程干预时相关业务表的状态更新逻辑")
		return errors.New("pageCode 不存在,请检查表单是否绑定流程模板以及模板是否发布。")
	}
	if err = w.Exec(sql, formIdUuid).Error; err != nil {
		return errors.New("流程干预后的业务表状态更新失败...请联系管理员")
	}
	return nil
}

// 当流程提交、退回时，可以根据流程所在节点等条件更新业务表单数据
func (w *WfApproveActionModel) handlerWfActionRelaBusinessLogic(wfParams data_type.ApproveActionParams) {
	// 如果是开始节点，那么将审批流程编号会写到业务表单中
	if wfParams.ApproveAction.WfNodeType == "custom-start" {
		switch wfParams.ApproveAction.PageCode {
		case "LeaveRequestForm":
			sql := `
			UPDATE  tb_leave_request_wf   SET   approve_no=?,wf_commit_user_id=?,wf_commit_user_info=?,wf_is_started=1,updated_at=now() WHERE  id=? and  approve_no=''
			`
			_ = w.Exec(sql, wfParams.ApproveAction.WfApproveNo,
				wfParams.ApproveAction.WfCommitUserId, wfParams.ApproveAction.WfCommitUserInfo,
				wfParams.ApproveAction.FormIdUuid)
		case "PurchaseContractForm":
			sql := `
			UPDATE  tb_purchase_contract   SET   approve_no=?,wf_commit_user_id=?,wf_commit_user_info=?,wf_is_started=1,updated_at=now() WHERE  id=? and  approve_no=''
			`
			_ = w.Exec(sql, wfParams.ApproveAction.WfApproveNo,
				wfParams.ApproveAction.WfCommitUserId, wfParams.ApproveAction.WfCommitUserInfo,
				wfParams.ApproveAction.FormIdUuid)
		// 其他审批流程一次添加匹配规则即可
		default:

		}
	}
}
