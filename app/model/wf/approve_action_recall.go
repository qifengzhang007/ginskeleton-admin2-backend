package wf

import "errors"

// 撤回流程
// @currentApproveStepId 流程当前表的id
// @approveNo 流程编号
// @nodeApproveMethod 当前节点的审批方式：1-单人单审，2-多人单审，3-多人并审，4-多人串审
// @curRecallUserId 当前操作人id
func (w *WfApproveActionModel) WfRecall(currentApproveStepId int, approveNo string, curRecallUserId int64) (err error) {
	var curApproveMethod int //记录当前步骤的审批方式
	sql := `
	SELECT   a.approve_method  FROM   tb_wf_approve_step_current  a WHERE   a.id=?
	`
	_ = w.Raw(sql, currentApproveStepId).First(&curApproveMethod)

	// 当前审批步骤在历史表的存在性
	sql = `
	SELECT  COUNT(*) AS counts  FROM   tb_wf_approve_step_history a WHERE  a.fk_wf_approve_step_current_id=?  AND  a.wf_approve_no=?  AND  a.fk_approve_user_id=?
	`
	var counts int64
	_ = w.Raw(sql, currentApproveStepId, approveNo, curRecallUserId).First(&counts)

	// 如果当前步骤为 3-多人并审，4-多人串审，并且并审、串申的人员已经开始审批，那么只能在当前节点操作
	if (curApproveMethod == 3 || curApproveMethod == 4) && counts > 0 {
		//删除历史步骤
		sql = `
		DELETE FROM  tb_wf_approve_step_history  WHERE  fk_wf_approve_step_current_id=?  and  wf_approve_no=? and fk_approve_user_id=? and    find_in_set(approve_method,'3,4')
		`
		if err = w.Exec(sql, currentApproveStepId, approveNo, curRecallUserId).Error; err != nil {
			return errors.New("撤回操作失败-请联系管理员排查日志")
		}
		// 如果存在加签(前置、后置) - 那么撤回后，前置加签人必须删除
		// 因为一个人在一个节点只有一次审批机会，因此撤回时，加签不管是前、后，都删除即可，撤回人重新设置为待审核人即可
		sql = `
		DELETE   FROM  tb_wf_approve_step_current_join_users  WHERE   fk_wf_approve_step_current_id=?  AND  add_signature_users_id=?
		`
		if err = w.Exec(sql, currentApproveStepId, curRecallUserId).Error; err != nil {
			return errors.New("多人串审、并审-撤回操作失败-请联系管理员排查日志")
		}
		// 将当前人的审核状态修改为未审核状态
		sql = `
			UPDATE    tb_wf_approve_step_current_join_users  a   SET a.status=0 WHERE a.fk_join_users_id=? AND a.fk_wf_approve_step_current_id=?
			`
		if err = w.Exec(sql, curRecallUserId, currentApproveStepId).Error; err != nil {
			return errors.New("多人串审、并审-撤回操作失败-请联系管理员排查日志")
		}
		// 修改当前步骤的审批人信息
		var waitApproveUsers string
		sql = `
		SELECT GROUP_CONCAT(a.fk_join_users_id    ORDER   BY  a.wf_priority  DESC,a.id  ASC   )  FROM  tb_wf_approve_step_current_join_users  a  WHERE   a.fk_wf_approve_step_current_id=?  AND a.status=0 
		`
		w.Raw(sql, currentApproveStepId).First(&waitApproveUsers)
		// 修改当前步骤的聚合审批人信息
		sql = `
		UPDATE  tb_wf_approve_step_current 
		SET  approve_final_users=?,
		approve_method=(case  when  approve_method_pre>0 then approve_method_pre else approve_method end ) ,
		approve_method_pre=0
		WHERE  id=?
		`
		if err = w.Exec(sql, waitApproveUsers, currentApproveStepId).Error; err != nil {
			return errors.New("多人串审、并审-撤回操作失败-请联系管理员排查日志")
		}

	} else {
		//  非 多人并审、串申的类型执行后续撤回逻辑
		sql = `
		select   fid  from  tb_wf_approve_step_current  where   id=?   and  status=1  and   wf_node_type  not  in ('custom-stop','custom-start')
		`
		var fid int64 // 表示前一步的审批步骤id
		w.Raw(sql, currentApproveStepId).First(&fid)
		if fid <= 0 {
			return errors.New("当前审批步骤不满足撤回条件 - 无法撤回")
		}
		//删除当前步骤审批人
		sql = `
		DELETE FROM  tb_wf_approve_step_current_join_users  WHERE  fk_wf_approve_step_current_id  IN (
			SELECT   id  from  tb_wf_approve_step_current  WHERE  fid=?
		)
		`
		if err = w.Exec(sql, fid).Error; err != nil {
			return errors.New("撤回操作失败-请联系管理员排查日志")
		}
		// 将上一步审批人更新为未审批状态
		sql = `
		UPDATE  tb_wf_approve_step_current_join_users  set  status=0 where   fk_wf_approve_step_current_id=?
		`
		if err = w.Exec(sql, fid).Error; err != nil {
			return errors.New("撤回操作失败-请联系管理员排查日志")
		}
		//删除历史步骤
		sql = `
		DELETE FROM  tb_wf_approve_step_history  WHERE  fk_wf_approve_step_current_id=?  and  wf_approve_no=? and fk_approve_user_id=?
		`
		if err = w.Exec(sql, fid, approveNo, curRecallUserId).Error; err != nil {
			return errors.New("撤回操作失败-请联系管理员排查日志")
		}
		//删除当前步骤 - 通过 fid 删除，这样可以兼容多分支流程存在其他并列的步骤信息
		sql = `
		DELETE FROM  tb_wf_approve_step_current  WHERE  fid=?
		`
		if err = w.Exec(sql, fid).Error; err != nil {
			return errors.New("撤回操作失败-请联系管理员排查日志")
		}
		//修改上一步为当前步骤
		sql = `
		UPDATE  tb_wf_approve_step_current  SET  status=1,updated_at=NOW()  WHERE  id=?
		`
		if err = w.Exec(sql, fid).Error; err != nil {
			return errors.New("撤回操作失败-请联系管理员排查日志")
		}
		// 节点状态记录表数据保持与撤回状态一致
		var preStepNodeId string // 前一步节点的id
		sql = "select   wf_cur_node_id  from  tb_wf_approve_step_current  where   id=?"
		w.Raw(sql, fid).First(&preStepNodeId)

		// 删除当前记录表对应的的状态
		var tmpId int64 // 节点对应的最新一条Id
		sql = " SELECT id FROM tb_wf_approve_node_line_status_params WHERE ele_id=?  and  approve_no=?  order  by  id  desc  LIMIT 1"
		w.Raw(sql, preStepNodeId, approveNo).First(&tmpId)
		// id +1 可以兼容多分支节点的状态(针对无分支的流程，会保留下一个连接线，但是影响不大)
		sql = `
	delete from tb_wf_approve_node_line_status_params   WHERE id >?  and  approve_no=? 
	`
		if err = w.Exec(sql, tmpId+1, approveNo).Error; err != nil {
			return errors.New("撤回操作失败-请联系管理员排查日志")
		}
		sql = `
	update tb_wf_approve_node_line_status_params set status='passing' WHERE id=?
	`
		if err = w.Exec(sql, tmpId).Error; err != nil {
			return errors.New("撤回操作失败-请联系管理员排查日志")
		}
	}

	return nil
}

// 退回到开始节点
func (w *WfApproveActionModel) WfBackToStart(currentApproveStepId, approveUserId int, approveNo, approveIdeas, mentionUserIds string) (err error) {

	var startNodeId int64 //查询流程编号对应开始节点相关的表id
	sql := `
	SELECT   id  FROM  tb_wf_approve_step_current  a  WHERE   a.wf_approve_no=?  AND   fid=0  
	`
	w.Raw(sql, approveNo).First(&startNodeId)
	if startNodeId <= 0 {
		return errors.New("查询开始节点失败 - 请联系管理员排查日志")
	}
	// 开始节点更新状态为 激活
	sql = `
	UPDATE  tb_wf_approve_step_current a SET   a.STATUS=1 ,updated_at=now() WHERE  a.id=?  AND   a.fid=0
	`
	if err = w.Exec(sql, startNodeId).Error; err != nil {
		return errors.New(approveNo + " - 更新开始节点状态为激活出错")
	}
	// 非开始节点更新状态为 失效
	sql = `
	UPDATE  tb_wf_approve_step_current  SET   STATUS=0  WHERE  wf_approve_no=? AND   fid!=0 
	`
	if err = w.Exec(sql, approveNo).Error; err != nil {
		return errors.New(approveNo + " - 更新非开始节点状态为失效出错")
	}
	// 将开始节点的审批人(发起人)插入审批表
	sql = `
	INSERT   INTO  tb_wf_approve_step_current_join_users(fk_wf_approve_step_current_id,fk_join_users_id,wf_priority,STATUS)
	SELECT  a.id,a.approve_final_users, 1,0  FROM  tb_wf_approve_step_current  a  WHERE   a.id=?  AND  NOT  EXISTS(
	SELECT 1  FROM  tb_wf_approve_step_current_join_users  b WHERE  b.fk_wf_approve_step_current_id=a.id AND  b.fk_join_users_id=a.approve_final_users
	)
	`
	if err = w.Exec(sql, startNodeId).Error; err != nil {
		return errors.New(approveNo + " - 流程退回发起人，开始节点审批人写入出错")
	}
	// 如果开始节点已经记录了流程发起人 - 则更新审批人状态为 未审批状态
	sql = `
	UPDATE  tb_wf_approve_step_current_join_users   SET  status=0  WHERE   fk_wf_approve_step_current_id=?  
	`
	if err = w.Exec(sql, startNodeId).Error; err != nil {
		return errors.New(approveNo + " - 流程退回发起人，开始节点审批人更新出错")
	}

	// 修改前端节点状态  开始节点为 passing
	sql = `
	UPDATE  tb_wf_approve_node_line_status_params  SET  STATUS='passing'   WHERE    approve_no=?  AND  node_type='custom-start'
	`
	if err = w.Exec(sql, approveNo).Error; err != nil {
		return errors.New(approveNo + " - 流程退回发起人，前端节点状态修改出错")
	}
	// 修改前端节点状态 - 非开始节点为 back
	sql = `
	UPDATE  tb_wf_approve_node_line_status_params  SET  STATUS='back'   WHERE    approve_no=?  AND  node_type!='custom-start'
	`
	if err = w.Exec(sql, approveNo).Error; err != nil {
		return errors.New(approveNo + " - 流程退回发起人，前端节点状态修改出错")
	}

	// 最后历史记录表写入记录
	sql = `
	INSERT  INTO  tb_wf_approve_step_history(fk_wf_approve_step_current_id,wf_approve_no,wf_node_type,wf_node_id,approve_method,wf_cur_node_title,
	is_view,fk_approve_user_id,approve_action,approve_ideas,start_datetime,mention_user_ids)
	SELECT  a.id,a.wf_approve_no,a.wf_node_type, a.wf_cur_node_id,a.approve_method, a.wf_cur_node_title,1,?, 'wfBackToStart',?,a.created_at,?
	FROM  tb_wf_approve_step_current  a  WHERE   a.id=?
	`
	if err = w.Exec(sql, approveUserId, approveIdeas, mentionUserIds, currentApproveStepId).Error; err != nil {
		return errors.New(approveNo + " - 流程退回发起人，历史记录写入出错")
	}
	// 本次退回时知会/抄送的人，写入未读消息记录
	var lastHistoryId int64
	_ = w.Raw("select  last_insert_id()  as  lastHistoryId").First(&lastHistoryId)
	if lastHistoryId > 0 {
		CreateWfApproveStepHisMentionMsgFactory("").SyncMentionUnread(approveNo, lastHistoryId, mentionUserIds)
	}

	return nil
}
