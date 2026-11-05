package wf_rela_business_hook

import (
	"errors"
	"ginskeleton/app/global/variable"

	"gorm.io/gorm"
)

// InterventionAterHandBusiness 流程干预之后，相关的业务表处理逻辑由开发者根据参数匹配，自行决定后续的处理逻辑
// @db 数据库连接句柄
// @wfApproveCurStepId 干预跳转的目标审批步骤 tb_wf_approve_step_current.id
// @formIdUuid 业务表单id
// @pageCode 业务表单唯一编码(与流程模板绑定的 page_code 一致)
// @isDeleteHistory 是否删除历史步骤信息：1=删除跳转到的目标步骤之后(不含目标步骤)的所有审批信息
// 注意：流程南北干预后必须需要重新设置业务表单状态字段,才能保证业务表处于审批中。
func InterventionAterHandBusiness(db *gorm.DB, wfApproveCurStepId int, formIdUuid, pageCode string, isDeleteHistory int) (err error) {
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
	if err = db.Exec(sql, formIdUuid).Error; err != nil {
		return errors.New("流程干预后的业务表状态更新失败...请联系管理员")
	}
	return nil
}
