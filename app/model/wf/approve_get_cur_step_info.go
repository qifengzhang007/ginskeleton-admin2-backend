package wf

// 1.根据审批流程id查询当前审批信息
// @approveNo 为空时，表示开始审批节点 - 需要返回表单绑定的流程设计表数据
func (w *WfApproveActionModel) GetCurApproveStep(approveNo, formPageCode string) (wfCurApproveStep WfCurApproveStepInfo) {
	var item WfStepItem
	sql := ""
	if approveNo == "" {
		// 首先获取当前步骤信息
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
	} else {
		// 首先获取当前步骤信息
		sql = `
		SELECT  
		a.id as  wf_approve_step_current_id, a.form_id_uuid,a.wf_node_type,a.wf_cur_node_id,a.wf_cur_node_title,a.approve_ideas,
		a.approve_method,(case  a.approve_method  when 1 then  '单人单审'  when 2 then '多人单审'  when 3 then  '多人并审'  when  4  then  '多人串审'  else '未知' end) as approve_method_name,
		b.*,a.approve_final_users ,c.id as  fk_add_user_id,c.real_name  AS   fk_add_user_name,a.status  AS  wf_status
		FROM   tb_wf_approve_step_current  a , tb_wf_approve_step_current_rela_full_graph b  , tb_users  c , tb_wf_approve_step_current_join_users d
		WHERE 
		a.status in(1,999)
		AND a.id=d.fk_wf_approve_step_current_id
        AND d.fk_join_users_id=c.id AND  d.status=0
		AND a.wf_approve_no=b.wf_approve_no  
		AND a.wf_approve_no=?  AND  a.wf_version=b.wf_version
		ORDER BY a.id  ASC 
		LIMIT  1
		`
		w.Debug().Raw(sql, approveNo).First(&item)
		// 补充当前审批节点的审批人
		unFinishApproveUsers := w.getApproveUserRealNameByCurStepId(int64(item.ApproveMethod), item.WfApproveStepCurrentId)
		item.ApproveFinalUsers = unFinishApproveUsers.FkJoinUsersIds
		item.ApproveFinalUsersRealName = unFinishApproveUsers.RealNames
		// 查询审批动作操作参数
		sql = `
		SELECT  approve_no,	node_type,ele_id,status  FROM  tb_wf_approve_node_line_status_params  WHERE  approve_no=?
		`
		w.Raw(sql, approveNo).Find(&wfCurApproveStep.ApproveActionParams)
		// 查询历史审批步骤明细
		sql = `
		SELECT DISTINCT a.wf_node_type,a.wf_cur_node_title AS  node_title,a.wf_node_id,a.fk_approve_user_id,b.real_name, a.approve_user_info,
		       (case  a.approve_method  when 1 then  '单人单审'  when 2 then '多人单审'  when 3 then  '多人并审'  when  4  then  '多人串审'  else '未知' end) as approve_method_name,
		       a.approve_ideas,a.approve_action,
		       (case  a.approve_action  when 'wfNext' then  '提交'  when 'wfBack' then '退回'  when 'wfSave' then  '保存'   
		           when 'wfFinish'     then  '审批结束'    when 'wfBackToStart' then  '退回发起人' 
		           when 'wfBeforeNext' then  '加签(前置)'  when 'wfNextAfter'   then  '提交+加签(后置)'  else '未知' end) AS   approve_action_name,
		    a.start_datetime,a.created_at,
		    ( SELECT    GROUP_CONCAT('@',c.real_name   order  by c.id  SEPARATOR ', ' )  FROM   tb_users  c    WHERE    FIND_IN_SET( c.id, a.mention_user_ids ) ) as  mention_users
		FROM  tb_wf_approve_step_history a ,  tb_users  b  
		WHERE   
		a.fk_approve_user_id=b.id
		AND a.wf_approve_no=? 
		ORDER  BY  a.id  ASC , a.start_datetime   ASC 
		`
		w.Raw(sql, approveNo).Find(&wfCurApproveStep.HistoryApproveStepDetail)
	}
	// 给历史步骤添加当前审批节点信息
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

	wfCurApproveStep.WfStepItem = item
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
