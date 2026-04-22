package wf

import (
	"errors"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
	"strconv"
	"strings"
)

// 流程新开始时插入开始节点
// @ApproveActionParams 流程操作参数
// @lastId  返回插入后的当前表id
func (w *WfApproveActionModel) insertStartNode(ApproveActionParams data_type.ApproveActionParams) (err error, lastId int) {
	if ApproveActionParams.ApproveAction.WfAction == "wfNext" && ApproveActionParams.ApproveAction.WfNodeType == "custom-start" {
		sql := `
		insert   into   tb_wf_approve_step_current (wf_approve_no,wf_version,form_id_uuid,wf_node_type,wf_cur_node_id,wf_cur_node_title,status,approve_final_users,remark,wf_title,wf_sub_title) 
		select  ?,?,?,?,?,?,?,?,?,?,?  from   dual  where   not  exists (select 1  from  tb_wf_approve_step_current a where  a.wf_approve_no=? and  a.wf_cur_node_id=?)
		`
		err = w.Exec(sql,
			ApproveActionParams.ApproveAction.WfApproveNo,
			ApproveActionParams.ApproveAction.WfVersion, ApproveActionParams.ApproveAction.FormIdUuid,
			ApproveActionParams.ApproveAction.WfNodeType, ApproveActionParams.ApproveAction.WfNodeId,
			ApproveActionParams.ApproveAction.WfNodeTitle, 1,
			strings.TrimLeft(ApproveActionParams.ApproveAction.AdditionUserIds+","+strconv.Itoa(ApproveActionParams.ApproveAction.WfCommitUserId), ","),
			"程序自动插入开始节点", ApproveActionParams.ApproveAction.WfApproveTitle, ApproveActionParams.ApproveAction.WfCommitUserInfo,
			ApproveActionParams.ApproveAction.WfApproveNo,
			ApproveActionParams.ApproveAction.WfNodeId).Error

		if err != nil {
			return errors.New("插入开始节点出错，请联系管理员排查日志"), 0
		}
		// 获取最后插入的id
		sql = "select   last_insert_id() as lastId"
		_ = w.Raw(sql).First(&lastId)
		// 只有首次提交才需要给 WfApproveStepCurrentId 赋值，后续出现的撤回退回等操作，无需赋值
		if lastId > 0 && ApproveActionParams.ApproveAction.WfApproveStepCurrentId == 0 {
			ApproveActionParams.ApproveAction.WfApproveStepCurrentId = lastId

			//首次插入开始节点以后 - 需要在审批人表继续插入审批记录，起草人默认为审批通过
			sql = `
			insert   into tb_wf_approve_step_current_join_users(fk_wf_approve_step_current_id,fk_join_users_id,wf_priority,status)
			select  ?,?,1,1  from  dual   where   not   exists(
			select  1  from  tb_wf_approve_step_current_join_users  a where   a.fk_wf_approve_step_current_id=? and  fk_join_users_id=?
			)
			`
			_ = w.Exec(sql, lastId, ApproveActionParams.ApproveAction.WfCommitUserId, lastId, ApproveActionParams.ApproveAction.WfCommitUserId)
		}
	}

	return
}
