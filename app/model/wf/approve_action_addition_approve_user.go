package wf

import (
	"errors"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
	"strconv"
	"strings"
)

// 加签(前置)人员参数项：用户id + 前端指定的审批优先级
type additionApproveUserItem struct {
	userId     int64
	wfPriority int64
}

// 解析前端提交的加签(前置)人员参数，格式：用户id|审批优先级，多个用户使用英文逗号分隔，例如：3|6,5|1
// 审批优先级完全由前端传递，后端不再参与排序
func parseAdditionApproveUsers(additionUserIds string) ([]additionApproveUserItem, error) {
	var users []additionApproveUserItem
	for item := range strings.SplitSeq(additionUserIds, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		fields := strings.Split(item, "|")
		if len(fields) != 2 {
			return nil, errors.New("加签(前置)人员参数格式错误, 正确格式: 用户id|审批优先级, 多个用户使用英文逗号分隔, 例如: 3|6,5|1")
		}
		userId, err := strconv.ParseInt(strings.TrimSpace(fields[0]), 10, 64)
		if err != nil || userId <= 0 {
			return nil, errors.New("加签(前置)人员参数格式错误, 用户id必须为正整数, 例如: 3|6,5|1")
		}
		wfPriority, err := strconv.ParseInt(strings.TrimSpace(fields[1]), 10, 64)
		if err != nil {
			return nil, errors.New("加签(前置)人员参数格式错误, 审批优先级必须为整数, 例如: 3|6,5|1")
		}
		users = append(users, additionApproveUserItem{userId: userId, wfPriority: wfPriority})
	}
	return users, nil
}

// AdditionApproveUsers 加签(前置)
// @wfApproveStepCurrentId 当前步骤表 id
// @curApproveUserId 当前审核人员id
// @additionUserIds 加签时提交的用户userids，格式：用户id|审批优先级，多个用户使用英文逗号分隔，例如：3|6,5|1
func (w *WfApproveActionModel) AdditionApproveUsers(wfApproveStepCurrentId, curApproveUserId int64, additionUserIds, approveIdeas, sqlCode string) error {
	additionUsers, err := parseAdditionApproveUsers(additionUserIds)
	if err != nil {
		return err
	}
	// 插入加签人员(已经存在于当前步骤的人员不重复插入)
	sql := `
		insert   into tb_wf_approve_step_current_join_users(type,fk_wf_approve_step_current_id,fk_join_users_id,wf_priority,add_signature_users_id)
		SELECT 2, ?, a.id,?,?  FROM   tb_users a WHERE  a.id=? and   not exists(
		select 1  from   tb_wf_approve_step_current_join_users   b  where   a.id=b.fk_join_users_id  and  b.fk_wf_approve_step_current_id=?
		)
		`
	// 更新审批人优先级(已存在的人员直接覆盖为前端传递的优先级，审批顺序完全由前端决定)
	updateSql := `
		UPDATE   tb_wf_approve_step_current_join_users   SET   wf_priority=? ,updated_at=now() WHERE   fk_wf_approve_step_current_id=?  AND   fk_join_users_id=?
		`
	for _, item := range additionUsers {
		if w.Exec(sql, wfApproveStepCurrentId, item.wfPriority, curApproveUserId, item.userId, wfApproveStepCurrentId).Error != nil {
			return errors.New("新增 加签(前置) 人员时出错, 请联系管理员检查后台日志")
		}
		if w.Exec(updateSql, item.wfPriority, wfApproveStepCurrentId, item.userId).Error != nil {
			return errors.New("更新加签人员审核顺序时出错, 请联系管理员检查后台日志")
		}
	}

	// 按照前端传递的优先级(wf_priority)重算当前步骤最终的审批人员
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
// @additionUsers  前端提交的加签人列表(用户id + 审批优先级)
func (w *WfApproveActionModel) commitAfterAddApproveUser(params data_type.ApproveActionParams, approveUserId int64, additionUsers []additionApproveUserItem) data_type.ApproveActionParams {
	// 存在加签（后置）审批人
	// 1. 修改当前节点审批方式为 串申，1-单人单审，2-多人单审，3-多人并审，4-多人串审
	// 2.给当前步骤的审批人追加加签人员
	params.ApproveAction.ApproveMethod = 4

	sql := `update   tb_wf_approve_step_current a   set a.approve_method_pre=a.approve_method ,a.approve_method=4 ,remark='存在加签(后置),系统强制修改为 多人串申' where    a.id=?`
	_ = w.Exec(sql, params.ApproveAction.WfApproveStepCurrentId)

	// 插入加签人员
	// 只插入前端明确提交的加签人；未明确加签自己时，自己不参与再次审批
	// 防重条件 add_signature_users_id!=0 表示已存在任意加签记录(该字段存执行加签操作人的userid,=0为流程正常设置的审批人)，避免同一人被重复加签
	sql = `
		insert   into tb_wf_approve_step_current_join_users(type,fk_wf_approve_step_current_id,fk_join_users_id,wf_priority,add_signature_users_id)
		SELECT 2, ?, a.id,?,?  FROM   tb_users a WHERE  a.id=? and   not exists(
		select 1  from   tb_wf_approve_step_current_join_users   b  where b.add_signature_users_id!=0 AND  a.id=b.fk_join_users_id  and  b.fk_wf_approve_step_current_id=?
		)
		`
	// 更新审批人优先级(已存在的人员直接覆盖为前端传递的优先级，审批顺序完全由前端决定)
	updateSql := `
		UPDATE   tb_wf_approve_step_current_join_users   SET   wf_priority=? ,updated_at=now() WHERE   fk_wf_approve_step_current_id=?  AND   fk_join_users_id=?
		`
	for _, item := range additionUsers {
		_ = w.Exec(sql, params.ApproveAction.WfApproveStepCurrentId, item.wfPriority, approveUserId, item.userId,
			params.ApproveAction.WfApproveStepCurrentId)
		_ = w.Exec(updateSql, item.wfPriority, params.ApproveAction.WfApproveStepCurrentId, item.userId)
	}

	// 按照前端传递的优先级(wf_priority)重算当前步骤最终的审批人员
	var tmpApproveFinalUsers = ""
	sql = `
		SELECT   GROUP_CONCAT(fk_join_users_id  ORDER  BY wf_priority DESC   SEPARATOR  ',')  AS  approve_final_users  FROM  tb_wf_approve_step_current_join_users  WHERE   fk_wf_approve_step_current_id=?  AND status=0
		`
	_ = w.Raw(sql, params.ApproveAction.WfApproveStepCurrentId).First(&tmpApproveFinalUsers)
	// 查询不到待审批人时不覆盖原有审批人信息
	if tmpApproveFinalUsers != "" {
		sql = `
		update  tb_wf_approve_step_current  set  approve_final_users =?,  updated_at=now()  where  id=?
		`
		_ = w.Exec(sql, tmpApproveFinalUsers, params.ApproveAction.WfApproveStepCurrentId)
	}

	return params
}
