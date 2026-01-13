package wf

import "goskeleton/app/model"

func CreateWfApproveStepFactory(sqlType string) *WfApproveStepModel {
	return &WfApproveStepModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

type WfApproveStepModel struct {
	model.BaseModel
}

func (w *WfApproveStepModel) TableName() string {
	return ""
}

// 1.根据审批流程id查询当前审批信息
// @approveNo 为空时，表示开始审批节点 - 需要返回表单绑定的流程设计表数据
func (w *WfApproveStepModel) GetCurApproveStep(approveNo, formPageCode string, curUserId int64) (item WfStepItem) {
	sql := ""
	if approveNo == "" {
		sql = `
		SELECT  a.*,b.real_name  AS   fk_add_user_name,? as  wf_approve_no
		FROM   tb_wf_design_info a  LEFT  JOIN  tb_users  b ON  a.fk_add_user_id=b.id
		WHERE    a.page_code=?  AND  a.status=1 
		AND  a.fk_add_user_id=b.id 
		ORDER   BY a.wf_version  DESC, a.updated_at  DESC  LIMIT  1
		`
		w.Raw(sql, approveNo, formPageCode).First(&item)
	} else {
		sql = `
		SELECT  
		b.*,c.real_name  AS   fk_add_user_name
		FROM   tb_wf_approve_step_current  a , tb_wf_approve_step_current_rela_full_graph b  , tb_users  c
		WHERE 
		FIND_IN_SET(?,a.approve_final_users)
		AND a.wf_approve_no=b.wf_approve_no
		AND   b.fk_add_user_id=c.id
		a.wf_approve_no='' 
		LIMIT  1
		`
		w.Raw(sql, curUserId).First(&item)
	}
	return
}

// 2.审批流程 - 前执行相关的表达式(条件判断、sql执行等)
func (w *WfApproveStepModel) WfActionBefore(approveNo string) {
	// 1.解析相关的审批人

	// 2.执行相关的sql语句

	//3.最终返回： 真、假
}

// 2.审批流程(提交、退回、保存等操作)
func (w *WfApproveStepModel) WfAction(approveNo string) {

}
