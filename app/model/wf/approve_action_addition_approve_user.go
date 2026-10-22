package wf

import (
	"errors"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
	"strings"
)

// AdditionApproveUsers 加签(前置)
// @wfApproveStepCurrentId 当前步骤表 id
// @curApproveUserId 当前审核人员id
// @additionUserIds 加签时提交的用户userids
func (w *WfApproveActionModel) AdditionApproveUsers(wfApproveStepCurrentId, curApproveUserId int64, additionUserIds, approveIdeas, sqlCode string) error {
	var curUserPriority int64
	sql := `
		SELECT  a.wf_priority FROM  tb_wf_approve_step_current_join_users a WHERE  a.fk_wf_approve_step_current_id=?  AND   a.fk_join_users_id=?  limit  1
		`
	w.Raw(sql, wfApproveStepCurrentId, curApproveUserId).First(&curUserPriority)
	// 插入加签人员
	sql = `
		insert   into tb_wf_approve_step_current_join_users(type,fk_wf_approve_step_current_id,fk_join_users_id,wf_priority,add_signature_users_id)
		SELECT 2, ?, a.id,?,?  FROM   tb_users a WHERE  FIND_IN_SET(a.id,?) and   not exists(
		select 1  from   tb_wf_approve_step_current_join_users   b  where   a.id=b.fk_join_users_id  and  b.fk_wf_approve_step_current_id=?
		)
		`
	if w.Exec(sql, wfApproveStepCurrentId, curUserPriority+1, curApproveUserId, additionUserIds, wfApproveStepCurrentId).Error != nil {
		return errors.New("新增 加签(前置) 人员时出错, 请联系管理员检查后台日志")
	}
	// 更新加签人员的优先级(可能部分用户已经存在，所以需要二次更新)
	sql = `
		UPDATE   tb_wf_approve_step_current_join_users   SET   wf_priority=wf_priority+? ,updated_at=now() WHERE   fk_wf_approve_step_current_id=?  AND FIND_IN_SET(fk_join_users_id,?)  AND   fk_join_users_id!=?
		`
	if w.Exec(sql, curUserPriority+1, wfApproveStepCurrentId, additionUserIds, curApproveUserId).Error != nil {
		return errors.New("更新加签人员审核顺序时出错, 请联系管理员检查后台日志")
	}

	// 更新加签人员的优先级(可能部分用户已经存在，所以需要二次更新)
	var tmpApproveFinalUsers = ""
	sql = `
		SELECT   GROUP_CONCAT(fk_join_users_id  ORDER  BY wf_priority DESC   SEPARATOR  ',')  AS  approve_final_users  FROM  tb_wf_approve_step_current_join_users  WHERE   fk_wf_approve_step_current_id=?  AND status=0 
		`
	if w.Raw(sql, wfApproveStepCurrentId).First(&tmpApproveFinalUsers).Error != nil {
		return errors.New("加签后 查询最新审批人员时出错, 请联系管理员检查后台日志")
	}

	// 更新当前步骤最终的审批人员 + 审核方式(多人串申)
	sql = `
		update  tb_wf_approve_step_current  set  approve_method_pre=approve_method,approve_method=4 ,approve_final_users =?,  remark ='存在加签(前置),系统强制修改为 多人串申', updated_at=now()  where  id=?
		`
	if w.Exec(sql, tmpApproveFinalUsers, wfApproveStepCurrentId).Error != nil {
		return errors.New("加签后 更新当前步骤表信息时出错, 请联系管理员检查后台日志")
	}

	// 历史表增加记录
	sql = `
	INSERT  INTO  tb_wf_approve_step_history(fk_wf_approve_step_current_id,wf_approve_no,wf_node_type,wf_node_id,approve_method,wf_cur_node_title,
	is_view,fk_approve_user_id,approve_action,approve_ideas,start_datetime)
	SELECT  a.id,a.wf_approve_no,a.wf_node_type, a.wf_cur_node_id,4, a.wf_cur_node_title,1,?, 'wfBeforeNext',?,a.created_at
	FROM  tb_wf_approve_step_current  a  WHERE   a.id=?
	`
	if w.Exec(sql, curApproveUserId, approveIdeas, wfApproveStepCurrentId).Error != nil {
		return errors.New("加签后 记录相关信息到历史表出错, 请联系管理员检查后台日志")
	}

	for tmpSql := range strings.SplitSeq(sqlCode, ";") {
		if len(tmpSql) > 5 {
			if w.Exec(tmpSql).Error != nil {
				return errors.New("加签前置动作 - 绑定的sql执行出错,请联系管理员检查后台日志")
			}
		}
	}
	return nil
}

// 加签(后置)， 开始处理正式业务前。处理相关的数据状态
// @params  审批提交参数
// @approveUserId  审批用户id
func (w *WfApproveActionModel) commitAfterAddApproveUser(params data_type.ApproveActionParams, approveUserId int64) data_type.ApproveActionParams {
	// 存在加签（后置）审批人
	// 1. 修改当前节点审批方式为 串申，1-单人单审，2-多人单审，3-多人并审，4-多人串审
	// 2.给当前步骤的审批人追加加签人员
	params.ApproveAction.ApproveMethod = 4

	sql := `update   tb_wf_approve_step_current a   set a.approve_method_pre=a.approve_method ,a.approve_method=4 ,remark='存在加签(后置),系统强制修改为 多人串申' where    a.id=?`
	_ = w.Exec(sql, params.ApproveAction.WfApproveStepCurrentId)

	var curUserPriority int64
	sql = `
		SELECT  a.wf_priority FROM  tb_users a WHERE  a.id=?  limit  1
		`
	_ = w.Raw(sql, approveUserId).First(&curUserPriority)

	// 插入加签人员
	// 只插入前端明确提交的加签人；未明确加签自己时，自己不参与再次审批
	// (明确加签自己时 FIND_IN_SET 仍会命中，自己作为加签人插入，需再次审批后流程才继续)
	// 防重条件 add_signature_users_id!=0 表示已存在任意加签记录(该字段存执行加签操作人的userid,=0为流程正常设置的审批人)，避免同一人被重复加签
	sql = `
		insert   into tb_wf_approve_step_current_join_users(type,fk_wf_approve_step_current_id,fk_join_users_id,wf_priority,add_signature_users_id)
		SELECT 2, ?, a.id,(case when a.id=? then a.wf_priority else a.wf_priority+?  end),?  FROM   tb_users a WHERE  FIND_IN_SET(a.id,?) and   not exists(
		select 1  from   tb_wf_approve_step_current_join_users   b  where b.add_signature_users_id!=0 AND  a.id=b.fk_join_users_id  and  b.fk_wf_approve_step_current_id=?
		)
		`
	_ = w.Exec(sql, params.ApproveAction.WfApproveStepCurrentId, approveUserId, curUserPriority,
		approveUserId, params.ApproveAction.AdditionUserIds,
		params.ApproveAction.WfApproveStepCurrentId)
	// 更新加签人员的优先级(可能部分用户已经存在，所以需要二次更新)
	sql = `
		UPDATE   tb_wf_approve_step_current_join_users   SET   wf_priority=(case when id=? then wf_priority else  wf_priority+?  end) ,updated_at=now() WHERE   fk_wf_approve_step_current_id=?  AND FIND_IN_SET(fk_join_users_id,?)  AND   fk_join_users_id!=?
		`
	_ = w.Exec(sql, approveUserId, curUserPriority, params.ApproveAction.WfApproveStepCurrentId, params.ApproveAction.AdditionUserIds, approveUserId)

	return params
}
