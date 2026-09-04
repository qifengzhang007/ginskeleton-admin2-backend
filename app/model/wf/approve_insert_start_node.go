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
	if (ApproveActionParams.ApproveAction.WfAction == "wfNext" || ApproveActionParams.ApproveAction.WfAction == "wfNextAfter") && ApproveActionParams.ApproveAction.WfNodeType == "custom-start" {
		// 加签(后置)审批人 + 发起人 合并后去重，避免出现 3,3 这样的重复值
		approveFinalUsers := strings.TrimLeft(ApproveActionParams.ApproveAction.AdditionUserIds+","+strconv.Itoa(ApproveActionParams.ApproveAction.WfCommitUserId), ",")
		if tmpUsers := w.sortAndDeduplicateUserIds(approveFinalUsers); tmpUsers != "" {
			approveFinalUsers = tmpUsers
		}
		sql := `
		insert   into   tb_wf_approve_step_current (wf_approve_no,wf_version,form_id_uuid,wf_node_type,wf_cur_node_id,wf_cur_node_title,status,approve_final_users,remark,wf_title,wf_sub_title)
		select  ?,?,?,?,?,?,?,?,?,?,?  from   dual  where   not  exists (select 1  from  tb_wf_approve_step_current a where  a.wf_approve_no=? and  a.wf_cur_node_id=?) 
		`
		result := w.Exec(sql,
			ApproveActionParams.ApproveAction.WfApproveNo,
			ApproveActionParams.ApproveAction.WfVersion, ApproveActionParams.ApproveAction.FormIdUuid,
			ApproveActionParams.ApproveAction.WfNodeType, ApproveActionParams.ApproveAction.WfNodeId,
			ApproveActionParams.ApproveAction.WfNodeTitle, 1,
			approveFinalUsers,
			"程序自动插入开始节点", ApproveActionParams.ApproveAction.WfApproveTitle, ApproveActionParams.ApproveAction.WfCommitUserInfo,
			ApproveActionParams.ApproveAction.WfApproveNo,
			ApproveActionParams.ApproveAction.WfNodeId)

		if result.Error != nil {
			return errors.New("插入开始节点出错，请联系管理员排查日志"), 0
		}
		if result.RowsAffected > 0 {
			// 获取最后插入的id
			sql = "select   last_insert_id() as lastId"
			_ = w.Raw(sql).First(&lastId)
		} else {
			// 开始节点已经存在(重复提交被 where not exists 拦截)，查询已存在的id返回
			// 注意：此处不能使用 last_insert_id()，它返回的是当前连接上一次成功插入的id，会拿到错误的数据
			sql = `select  id  from   tb_wf_approve_step_current  where   wf_approve_no=?  and  wf_cur_node_id=?   limit  1`
			_ = w.Raw(sql, ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.ApproveAction.WfNodeId).First(&lastId)
		}
		// 只有首次提交才需要给 WfApproveStepCurrentId 赋值，后续出现的撤回退回等操作，无需赋值
		if lastId > 0 && ApproveActionParams.ApproveAction.WfApproveStepCurrentId == 0 {
			ApproveActionParams.ApproveAction.WfApproveStepCurrentId = lastId

			//首次插入开始节点以后 - 需要在审批人表继续插入审批记录，起草人默认为审批通过
			sql = `
			insert   into tb_wf_approve_step_current_join_users(fk_wf_approve_step_current_id,fk_join_users_id,wf_priority,status)
			select  ?,?,1,0  from  dual   where   not   exists(
			select  1  from  tb_wf_approve_step_current_join_users  a where   a.fk_wf_approve_step_current_id=? and  fk_join_users_id=?
			)
			`
			_ = w.Exec(sql, lastId, ApproveActionParams.ApproveAction.WfCommitUserId, lastId, ApproveActionParams.ApproveAction.WfCommitUserId)
		}
	}

	return
}

// 复用数据库已经存在的流程信息，防止首次提交失败后、再次提交时生成第二个流程编号、插入第二个开始节点(出现 fid=0 重复的脏数据)
// 场景1：请求未携带流程编号，但是同一个表单(form_id_uuid)已经存在停留在开始节点、且状态为进行中(status=1)的流程，直接复用
// 场景2：请求携带了流程编号、但是未携带当前步骤id，按照 流程编号+当前节点id 定位进行中的步骤，直接复用
// 复用成功返回true，同时流程编号、当前步骤id会被修正为数据库真实值；
// 多人并审(3)、多人串审(4)的审批方式以数据库为准(例如首次提交时存在加签，节点审批方式已经被强制修改为4)
func (w *WfApproveActionModel) reuseExistsApproveInfo(params *data_type.ApproveActionParams) bool {
	var stepId, approveMethod int
	var approveNo string
	if params.ApproveAction.WfApproveNo == "" {
		// 表单id为空，无法定位业务表单，不复用
		if params.ApproveAction.FormIdUuid == "" {
			return false
		}
		sql := `
		select  a.id, a.wf_approve_no, a.approve_method  from  tb_wf_approve_step_current  a
		where   a.form_id_uuid=?  and  a.wf_node_type='custom-start'  and  a.status=1
		order   by  a.id  desc  limit  1
		`
		w.Raw(sql, params.ApproveAction.FormIdUuid).Row().Scan(&stepId, &approveNo, &approveMethod)
	} else {
		sql := `
		select  id, wf_approve_no, approve_method  from  tb_wf_approve_step_current
		where   wf_approve_no=?  and  wf_cur_node_id=?  and  status=1
		order   by  id  desc  limit  1
		`
		w.Raw(sql, params.ApproveAction.WfApproveNo, params.ApproveAction.WfNodeId).Row().Scan(&stepId, &approveNo, &approveMethod)
		if stepId <= 0 {
			// 当前节点未命中，退而求其次：复用该流程编号最新的进行中步骤
			sql = `
			select  id, wf_approve_no, approve_method  from  tb_wf_approve_step_current
			where   wf_approve_no=?  and  status=1
			order   by  id  desc  limit  1
			`
			w.Raw(sql, params.ApproveAction.WfApproveNo).Row().Scan(&stepId, &approveNo, &approveMethod)
		}
	}
	if stepId > 0 && approveNo != "" {
		params.ApproveAction.WfApproveNo = approveNo
		params.ApproveAction.WfApproveStepCurrentId = stepId
		if approveMethod == 3 || approveMethod == 4 {
			params.ApproveAction.ApproveMethod = approveMethod
		}
		return true
	}
	return false
}
