package wf

import (
	"strconv"
	"strings"
)

// 1.根据审批流程id查询当前审批信息
// @approveNo 为空时，表示开始审批节点 - 需要返回表单绑定的流程设计表数据
// @userId 当前登录用户id，多分支并审时用于从多条待办中筛选出属于当前登录人的待办
func (w *WfApproveActionModel) GetCurApproveStep(approveNo, formPageCode string, userId int64) (wfCurApproveStep WfCurApproveStepInfo) {
	// 当前流程的所有待办：单线审批时只有一条；多分支并审时可能有多条
	var items []WfStepItem
	sql := ""
	if approveNo == "" {
		// 首先获取当前步骤信息
		var item WfStepItem
		sql = `
		SELECT  a.*,b.real_name  AS   fk_add_user_name,? as  wf_approve_no
		FROM   tb_wf_design_info a  LEFT  JOIN  tb_users  b ON  a.fk_add_user_id=b.id
		WHERE    a.page_code=?  AND  a.status=1 
		AND  a.fk_add_user_id=b.id 
		ORDER   BY a.wf_version  DESC, a.id  DESC  LIMIT  1
		`
		w.Raw(sql, approveNo, formPageCode).First(&item)
		item.WfNodeType = "custom-start"
		item.WfCurNodeTitle = "开始"
		item.WfCurNodeId = ""
		item.ApproveMethod = 1
		wfCurApproveStep.ApproveActionParams = []ApproveActionParams{}
		items = append(items, item)
	} else {
		// 首先获取当前步骤信息（多分支并审时可能存在多条待办）
		sql = `
			SELECT
			a.id AS wf_approve_step_current_id, a.form_id_uuid, a.wf_node_type,
			a.wf_cur_node_id, a.wf_cur_node_title, a.approve_ideas,
			a.approve_method,
			CASE a.approve_method
			WHEN 1 THEN '单人单审'
			WHEN 2 THEN '多人单审'
			WHEN 3 THEN '多人并审'
			WHEN 4 THEN '多人串审'
			ELSE '未知' END AS approve_method_name,
			b.*,
			a.approve_final_users,
			c.id AS fk_add_user_id,
			c.real_name AS fk_add_user_name,
			a.status AS wf_status,
			a.interv_flag
			FROM tb_wf_approve_step_current a
			JOIN tb_wf_approve_step_current_rela_full_graph b
			ON a.wf_approve_no = b.wf_approve_no
			AND a.wf_version    = b.wf_version
			JOIN tb_wf_approve_step_current_join_users d
			ON a.id = d.fk_wf_approve_step_current_id
			AND d.status = 0
			JOIN tb_users c
			ON c.id = d.fk_join_users_id
			WHERE a.status IN (1, 999)
			AND a.wf_approve_no =?
			GROUP BY a.id, b.id, c.id
			ORDER BY a.id ASC;
		`
		w.Raw(sql, approveNo).Find(&items)
		// 循环补充每条待办的审批人信息
		for i := range items {
			unFinishApproveUsers := w.getApproveUserRealNameByCurStepId(int64(items[i].ApproveMethod), items[i].WfApproveStepCurrentId)
			items[i].ApproveFinalUsers = unFinishApproveUsers.FkJoinUsersIds
			items[i].ApproveFinalUsersRealName = unFinishApproveUsers.RealNames
		}
		// 查询审批动作操作参数
		sql = `
		SELECT  approve_no,	node_type,ele_id,status  FROM  tb_wf_approve_node_line_status_params  WHERE  approve_no=?
		`
		w.Raw(sql, approveNo).Find(&wfCurApproveStep.ApproveActionParams)
		// 查询历史审批步骤明细
		sql = `
			SELECT
			a.wf_node_type,
			a.wf_cur_node_title AS node_title,
			a.wf_node_id,
			a.fk_approve_user_id,
			b.real_name,
			a.approve_user_info,
			(CASE a.approve_method
			WHEN 1 THEN '单人单审'
			WHEN 2 THEN '多人单审'
			WHEN 3 THEN '多人并审'
			WHEN 4 THEN '多人串审'
			ELSE '未知' END) AS approve_method_name,
			a.approve_ideas,
			a.approve_action,
			(CASE a.approve_action
			WHEN 'wfNext' THEN '提交'
			WHEN 'wfBack' THEN '退回'
			WHEN 'wfSave' THEN '保存'
			WHEN 'wfFinish' THEN '审批结束'
			WHEN 'wfBackToStart' THEN '退回发起人'
			WHEN 'wfBeforeNext' THEN '加签(前置)'
			WHEN 'wfNextAfter' THEN '提交+加签(后置)'
			ELSE '未知' END) AS approve_action_name,
			a.start_datetime,
			a.created_at,
			(SELECT IFNULL(
			GROUP_CONCAT(
			CONCAT('@', c.real_name, '/',
			IF(EXISTS(SELECT 1
			FROM tb_wf_approve_step_his_mention_mgs m
			WHERE m.fk_wf_approve_step_history_id = a.id
			AND m.fk_users_id = c.id
			AND m.is_read = 1), '已读', '未读'))
			ORDER BY c.id SEPARATOR ', '), '')
			FROM tb_users c
			WHERE FIND_IN_SET(c.id, a.mention_user_ids)) AS mention_users
			FROM tb_wf_approve_step_history a
			JOIN tb_users b ON a.fk_approve_user_id = b.id
			WHERE a.wf_approve_no = ?
			ORDER BY a.id ASC, a.start_datetime ASC;
		`
		w.Raw(sql, approveNo).Find(&wfCurApproveStep.HistoryApproveStepDetail)
	}
	// 给历史步骤添加当前审批节点信息（多分支并审时需追加多条）
	for i := range items {
		item := items[i]
		if item.WfNodeType != "custom-stop" {
			tmpApproveActionName := "待审批"
			if item.WfStatus == 999 {
				tmpApproveActionName = "审批已中止"
			}
			wfCurApproveStep.HistoryApproveStepDetail = append(wfCurApproveStep.HistoryApproveStepDetail, historyApproveStep{
				WfNodeType:        item.WfNodeType,
				NodeTitle:         item.WfCurNodeTitle,
				WfNodeId:          item.WfCurNodeId,
				FkApproveUserId:   0,                              // 对于当前步骤来说，该字段无效
				RealName:          item.ApproveFinalUsersRealName, //待审批人姓名列表
				ApproveIdeas:      item.ApproveIdeas,
				ApproveMethodName: item.ApproveMethodName,
				ApproveAction:     "-", //  当前步骤的标记
				ApproveActionName: tmpApproveActionName,
				StartDatetime:     "-",
				CreatedAt:         "-",
				WfStatus:          item.WfStatus,
			})
		}
		// 从多条待办中筛选出属于当前登录人的待办
		if userId > 0 && strings.Contains(","+item.ApproveFinalUsers+",", ","+strconv.FormatInt(userId, 10)+",") {
			wfCurApproveStep.WfStepItem = item
			break
		}
	}
	// 未匹配到当前登录人的待办时（例如管理员查看流程）,兜底取第一条待办
	if wfCurApproveStep.WfStepItem.Id == 0 && len(items) > 0 {
		wfCurApproveStep.WfStepItem = items[0]
	}

	return
}

// 根据当前审批节点id查询没有完成审批的人
// @wfApproveStepCurrentId  表示当前审批表的id，int 类型
func (w *WfApproveActionModel) getApproveUserRealNameByCurStepId(ApproveMethod, wfApproveStepCurrentId int64) (tmpItem JoinApproveUsers) {
	if wfApproveStepCurrentId == 0 {
		return tmpItem
	}
	sql := `
	SELECT   
	    (case ?  when 4  then  ifnull(GROUP_CONCAT(DISTINCT b.real_name  ORDER  BY a.wf_priority  DESC, a.id  ASC SEPARATOR ' —> '),'') 
	     else  ifnull(GROUP_CONCAT(DISTINCT b.real_name  ORDER  BY a.wf_priority  DESC, a.id  ASC SEPARATOR '、 '),'')   end )   AS real_names,
	     IFNULL(GROUP_CONCAT(DISTINCT a.fk_join_users_id  ORDER  BY a.wf_priority  DESC, a.id  ASC SEPARATOR ','),'')  AS fk_join_users_ids 
	FROM   tb_wf_approve_step_current_join_users  a , tb_users  b  
	WHERE
	a.status=0
	AND a.fk_join_users_id=b.id
	AND  a.fk_wf_approve_step_current_id=?
	`
	w.Raw(sql, ApproveMethod, wfApproveStepCurrentId).First(&tmpItem)
	return

}
