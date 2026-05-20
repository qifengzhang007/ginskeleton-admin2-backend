package wf

import "errors"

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
