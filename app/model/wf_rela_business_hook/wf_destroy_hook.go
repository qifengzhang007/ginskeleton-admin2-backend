package wf_rela_business_hook

import "gorm.io/gorm"

// 当流程信息被删除时，重置业务表的数据
// @param db 数据库连接
// @param pageCode 业务流程审批模板编码
// @param formIdUuid 业务表单id
// @param approveNo 流程审批编号
func ResetBusinessData(db *gorm.DB, pageCode, formIdUuid, approveNo string) {
	switch pageCode {
	case "LeaveRequestForm":
		sql := `
			UPDATE  tb_leave_request_wf   SET  status=1, approve_no='',wf_is_started=0,updated_at=now() WHERE  id=? and  approve_no=?
			`
		_ = db.Exec(sql, formIdUuid, approveNo)
	case "PurchaseContractForm":
		sql := `
			UPDATE  tb_purchase_contract   SET  status=1, approve_no='',wf_is_started=0,updated_at=now() WHERE  id=? and  approve_no=?
			`
		_ = db.Exec(sql, formIdUuid, approveNo)
	// 其他审批流程一次添加匹配规则即可
	default:

	}
}
