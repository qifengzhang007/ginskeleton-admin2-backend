package wf_rela_business_hook

import "gorm.io/gorm"

// SaveWf 当流程保存时，触发相关的hook函数。
// 第一次创建流程时，表单没有生成流程编号，保存后才能生成，hook函数将流程编号回写到业务表单字段中
// @param db 数据库连接
// @param pageCode 业务流程审批模板编码
// @param formIdUuid 业务表单id
// @param approveNo 流程审批编号
func SaveWf(db *gorm.DB, pageCode, formIdUuid, approveNo string) {
	switch pageCode {
	case "LeaveRequestForm":
		sql := `
			UPDATE  tb_leave_request_wf   SET  approve_no=?,updated_at=now() WHERE  id=? and  approve_no=''
			`
		_ = db.Exec(sql, approveNo, formIdUuid)
	case "PurchaseContractForm":
		sql := `
			UPDATE  tb_purchase_contract   SET   approve_no=?,updated_at=now() WHERE  id=? and  approve_no=''
			`
		_ = db.Exec(sql, approveNo, formIdUuid)
	// 其他审批流程一次添加匹配规则即可
	default:

	}
}
