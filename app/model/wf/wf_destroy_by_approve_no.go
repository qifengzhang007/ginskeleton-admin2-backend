package wf

import (
	"errors"
	"ginskeleton/app/model/wf_rela_business_hook"
)

// 通过流程编号 - 删除流程相关的审批信息
// @param formIdUuid 业务表单id
// @param approveNo 流程审批编号
func (w *WfApproveActionModel) DestroyByApproveNo(pageCode, formIdUuid, approveNo string) error {
	sql := "call proc_delete_wf_by_approve_no(?)" // 删除工作流审批信息
	if err := w.Exec(sql, approveNo).Error; err != nil {
		return errors.New("删除流程审批信息失败，请联系管理员.")
	}

	// 重置业务表数据状态
	wf_rela_business_hook.ResetBusinessData(w.DB, pageCode, formIdUuid, approveNo)
	return nil
}
