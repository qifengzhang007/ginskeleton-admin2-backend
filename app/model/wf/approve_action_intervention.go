package wf

import (
	"errors"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
	"ginskeleton/app/model/wf_rela_business_hook"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// 本文件的主要功能——流程干预功能 - 适用于 admin等管理员对流程进行干预、审批节点跳转。
// 1、干预功能需求：
// 1、1 根据流程审批编号 - 查询该流程可以被干预的所有审批节点，相关sql如下，
// 1、2 干预功能具体描述——基于可以被干预的审批节点，由前端用户在节点选择，表示干预到哪个节点，二次查询接口，展示选中步骤的参与审批人信息，由前端用户自行修改干预后的审批人。

//	根据流程审批编号 - 查询该流程可以被干预的所有审批节点
//
// @approveNo 流程审批编号，例如：wf-LeaveRequestForm-2026-0000023
// return @list 该流程编号下的全部审批步骤(包含已审批、进行中)，由前端用户自行选择干预到哪一个节点
func (w *WfApproveActionModel) GetWfApproveStepsByApproveNo(approveNo string) (list []WfInterventionStepItem) {
	sql := `
	SELECT
	a.id,a.fid,a.wf_title,a.wf_sub_title,a.wf_approve_no,a.wf_version,a.form_id_uuid,a.wf_node_type,
	a.wf_cur_node_id,a.wf_cur_node_title,a.approve_method,
	(case  a.approve_method  when 1 then '单人单审'  when 2 then '多人单审'  when 3 then '多人并审'  when 4 then '多人串审'  else '未知' end) as approve_method_name,
	a.approve_final_users,
	( SELECT IFNULL(GROUP_CONCAT(b.real_name ORDER BY b.wf_priority DESC SEPARATOR '、'),'') FROM tb_users b WHERE FIND_IN_SET(b.id,a.approve_final_users) ) as approve_final_users_real_name,
	a.status,a.created_at,a.updated_at
	FROM tb_wf_approve_step_current a
	WHERE a.wf_approve_no=?
	ORDER BY a.fid ASC, a.id ASC
	`
	_ = w.Raw(sql, approveNo).Find(&list)
	return
}

// 查询当前步骤审批人列表
// @currentStepId 当前审批步骤表 tb_wf_approve_step_current 的id
// return @list 该步骤的全部参与审批人(包含已审批、待审批)，用于前端用户指定干预后的审批人
func (w *WfApproveActionModel) GetCurrentStepJoinUsersByStepId(currentStepId int) (list []WfInterventionStepJoinUserItem) {
	sql := `
	SELECT
	a.id,a.fk_wf_approve_step_current_id,a.fk_join_users_id,a.wf_priority,a.status,
	b.user_name,b.real_name
	FROM tb_wf_approve_step_current_join_users a
	LEFT JOIN tb_users b ON a.fk_join_users_id=b.id
	WHERE a.fk_wf_approve_step_current_id=?
	ORDER BY a.wf_priority DESC, a.id ASC
	`
	_ = w.Raw(sql, currentStepId).Find(&list)
	return
}

// 流程干预确认
// 前端用户选中需要干预的步骤、指定该步骤重新参与的审批人信息(参数使用json方式一次性提交，参考 WfAction 的整体提交方式)
// 处理逻辑(假设原来在审批节点A，干预到审批节点B)：
// 1、将本流程当前进行中(status=1)的审批节点(节点A)状态修改为已审批(status=0)，节点A的审批人记录(包含已审、未审状态)全部保留，不做任何修改、删除；
// 2、将审批节点B的状态修改为进行中(status=1)，同时更新审批方式(approve_method)、最终审批人(approve_final_users)，两个值均由前端用户提交的参数决定；
// 3、审批节点B的相关审批人使用前端提交的人员覆盖：先删除B节点旧的审批人记录，再插入前端指定的审批人，审批状态(status)也由前端提交的参数决定。
// @userId 当前登录用户id，即执行干预操作的管理员id，主要用于记录操作日志
func (w *WfApproveActionModel) Intervention(ctx *gin.Context, userId int64) (err error) {
	tmpParams, isOk := ctx.MustGet(variable.SystemWfInterventionParamsKey).(data_type.InterventionParams)
	if !isOk {
		return errors.New("流程干预参数解析失败，请检查提交的参数")
	}

	// 1.审批人参数处理：提取审批人id拼接为英文逗号分隔的字符串，再按照 tb_users.wf_priority 排序+去重
	if len(tmpParams.JoinApproveFinalUsers) == 0 {
		return errors.New("干预后的审批人不能为空，请重新指定审批人")
	}
	// 干预后的审批人中必须至少有一名待审核(status=0)的人员，
	// 否则该步骤将没有任何待办，流程无法继续推进，前端也会因查询不到当前步骤而报错
	hasWaitApproveUser := false
	for _, item := range tmpParams.JoinApproveFinalUsers {
		if item.Status == 0 {
			hasWaitApproveUser = true
			break
		}
	}
	if !hasWaitApproveUser {
		return errors.New("干预后的审批人不能全部为已审核状态，必须至少保留一名待审核的审批人，否则流程将无法继续推进")
	}
	tmpUserIds := make([]string, 0, len(tmpParams.JoinApproveFinalUsers))
	for _, item := range tmpParams.JoinApproveFinalUsers {
		tmpUserIds = append(tmpUserIds, strconv.Itoa(item.UserId))
	}
	finalApproveUserIds := w.sortAndDeduplicateUserIds(strings.Join(tmpUserIds, ","))
	if finalApproveUserIds == "" {
		return errors.New("指定的审批人在系统中不存在，请重新选择审批人")
	}

	// 2.校验被干预的审批步骤(目标节点B)是否存在、节点类型是否允许干预，同时获取流程编号(用于定位原进行中的节点A)
	var stepInfo struct {
		WfApproveNo string
		WfNodeType  string
	}
	sql := `SELECT wf_approve_no,wf_node_type FROM tb_wf_approve_step_current WHERE id=?`
	if err = w.Raw(sql, tmpParams.TargetStepId).First(&stepInfo).Error; err != nil || stepInfo.WfNodeType == "" {
		return errors.New("被干预的审批步骤不存在，请刷新页面后重试")
	}

	// 3.干预到目标节点之前，将当前审批编号下可能已经被干预的审批节点状态全部设置为已审批(status=0)
	if tmpParams.IsDeleteHistory == 0 {
		//将被干预之前可能存在的已经被干预过的审批节点审核人都设置为已审核(status=1)
		sql = `
		update  tb_wf_approve_step_current_join_users  set status=1 ,updated_at=NOW() WHERE   fk_wf_approve_step_current_id in (
		SELECT id FROM   tb_wf_approve_step_current   where  wf_approve_no=?  and interv_flag=1
		) 
		`
		_ = w.Exec(sql, stepInfo.WfApproveNo)
		// 将当前步骤表中可能已经被干预过的审批节点状态全部设置为已审批(status=0)
		sql = ` UPDATE tb_wf_approve_step_current SET status=0,interv_flag=0,updated_at=NOW() WHERE wf_approve_no=? and interv_flag=1`
		_ = w.Exec(sql, stepInfo.WfApproveNo)
	}

	// 4.将被干预到的目标审批节点状态修改为进行中(status=1)，同时更新审批方式、最终审批人
	sql = `
	UPDATE tb_wf_approve_step_current
	SET approve_method=?,approve_final_users=?,status=1,interv_flag=(case when (wf_node_type='custom-stop' or ?=1) then 0 else 1 end),updated_at=NOW()
	WHERE id=?
	`
	if err = w.Exec(sql, tmpParams.ApproveMethod, finalApproveUserIds, tmpParams.IsDeleteHistory, tmpParams.TargetStepId).Error; err != nil {
		return errors.New("更新当前审批步骤信息出错，请联系管理员排查日志")
	}

	// 5.审批节点B的相关审批人使用前端提交的人员覆盖：先删除旧的审批人记录
	sql = `DELETE FROM tb_wf_approve_step_current_join_users WHERE fk_wf_approve_step_current_id=?`
	if err = w.Exec(sql, tmpParams.TargetStepId).Error; err != nil {
		return errors.New("重置当前步骤审批人信息出错，请联系管理员排查日志")
	}
	// 6.插入前端指定的审批人，审批状态(status)由前端提交的参数决定
	if err = w.insertCurrentApproveUserForIntervention(tmpParams.TargetStepId, finalApproveUserIds, tmpParams.JoinApproveFinalUsers); err != nil {
		return errors.New("保存当前步骤审批人信息出错，请联系管理员排查日志")
	}

	// 7.查询目标步骤绑定的业务表单id、业务编码，交给流程与业务绑定逻辑处理(是否删除历史步骤、业务表状态更新)
	var busiInfo struct {
		FormIdUuid string
		PageCode   string
	}
	sql = `
	SELECT a.form_id_uuid,b.page_code FROM tb_wf_approve_step_current a
	INNER JOIN tb_wf_approve_step_current_rela_full_graph b ON a.wf_approve_no=b.wf_approve_no
	WHERE a.id=?
	`
	if err = w.Raw(sql, tmpParams.TargetStepId).First(&busiInfo).Error; err != nil || busiInfo.PageCode == "" {
		return errors.New("查询流程绑定的业务表单信息失败，请检查表单是否绑定流程模板以及模板是否发布。")
	}

	// 干预之后，是否删除相关的历史审批步骤信息处理逻辑
	if tmpParams.IsDeleteHistory == 1 {
		if err = w.deleteInterventionAfterSteps(tmpParams.TargetStepId); err != nil {
			return
		}
	}

	// 流程干预后处理业务表状态等
	if err = wf_rela_business_hook.InterventionAterHandBusiness(w.DB, tmpParams.TargetStepId, busiInfo.FormIdUuid, busiInfo.PageCode, tmpParams.IsDeleteHistory); err != nil {
		return
	}

	variable.ZapLog.Sugar().Infof("流程干预：步骤id=%d,节点类型=%s,操作人=%d,审批方式=%d,最终审批人=%s,is_delete_history=%d",
		tmpParams.TargetStepId, stepInfo.WfNodeType, userId, tmpParams.ApproveMethod, finalApproveUserIds, tmpParams.IsDeleteHistory)
	return nil
}

// 删除目标审批步骤之后(不含目标步骤)的全部审批信息 - 流程干预专用(is_delete_history=1)
// 删除范围：目标步骤自身已产生的历史审批记录(该步骤将被重新审批，旧历史必须清除)、
// 目标步骤之后的历史步骤表(tb_wf_approve_step_history)、历史步骤关联的知会/抄送消息(tb_wf_approve_step_his_mention_mgs)、
// 当前步骤表(tb_wf_approve_step_current)、审批人信息表(tb_wf_approve_step_current_join_users)，
// 以及目标节点之后审批图状态记录(tb_wf_approve_node_line_status_params)
// @targetStepId 干预跳转的目标审批步骤 tb_wf_approve_step_current.id
func (w *WfApproveActionModel) deleteInterventionAfterSteps(targetStepId int) (err error) {
	// 1.查询目标步骤信息：流程编号、目标节点id
	var targetStep struct {
		WfApproveNo string
		WfCurNodeId string
	}
	sql := `SELECT wf_approve_no,wf_cur_node_id FROM tb_wf_approve_step_current WHERE id=?`
	if err = w.Raw(sql, targetStepId).First(&targetStep).Error; err != nil || targetStep.WfApproveNo == "" {
		return errors.New("被干预的审批步骤不存在，无法删除历史步骤信息")
	}

	// 2.依据 fid 链收集目标步骤之后的所有步骤id、审批节点id(兼容多分支流程中并列的后续步骤)
	afterStepIds := make([]int, 0)
	afterStepNodeIds := make([]string, 0)
	lastIds := []int{targetStepId}
	for len(lastIds) > 0 {
		tmpSteps := make([]struct {
			Id          int
			WfCurNodeId string
		}, 0)
		sql = `SELECT id,wf_cur_node_id FROM tb_wf_approve_step_current WHERE wf_approve_no=? AND fid IN (?)`
		if err = w.Raw(sql, targetStep.WfApproveNo, lastIds).Find(&tmpSteps).Error; err != nil {
			return errors.New("查询目标步骤之后的审批步骤出错，请联系管理员排查日志")
		}
		lastIds = make([]int, 0, len(tmpSteps))
		for _, item := range tmpSteps {
			lastIds = append(lastIds, item.Id)
			afterStepIds = append(afterStepIds, item.Id)
			if item.WfCurNodeId != "" {
				afterStepNodeIds = append(afterStepNodeIds, item.WfCurNodeId)
			}
		}
	}

	// 3.删除目标步骤自身已产生的历史审批记录及其关联的知会/抄送消息
	//   原因：目标步骤之前被审批时已在历史步骤表留下记录，干预后该步骤重新激活为进行中，
	//   若不清除，再次审批后会生成重复的历史记录(同一 fk_wf_approve_step_current_id 出现多条)
	sql = `
	DELETE m FROM tb_wf_approve_step_his_mention_mgs m
	INNER JOIN tb_wf_approve_step_history h ON m.fk_wf_approve_step_history_id=h.id
	WHERE m.wf_approve_no=? AND h.fk_wf_approve_step_current_id=?
	`
	if err = w.Exec(sql, targetStep.WfApproveNo, targetStepId).Error; err != nil {
		return errors.New("删除目标步骤的知会消息记录出错，请联系管理员排查日志")
	}
	sql = `DELETE FROM tb_wf_approve_step_history WHERE wf_approve_no=? AND fk_wf_approve_step_current_id=?`
	if err = w.Exec(sql, targetStep.WfApproveNo, targetStepId).Error; err != nil {
		return errors.New("删除目标步骤的历史审批记录出错，请联系管理员排查日志")
	}

	if len(afterStepIds) > 0 {
		// 4.删除目标步骤之后的历史步骤关联的知会/抄送消息(必须在删除历史步骤之前执行，否则无法关联)
		sql = `
		DELETE m FROM tb_wf_approve_step_his_mention_mgs m
		INNER JOIN tb_wf_approve_step_history h ON m.fk_wf_approve_step_history_id=h.id
		WHERE m.wf_approve_no=? AND h.fk_wf_approve_step_current_id IN (?)
		`
		if err = w.Exec(sql, targetStep.WfApproveNo, afterStepIds).Error; err != nil {
			return errors.New("删除目标步骤之后的知会消息记录出错，请联系管理员排查日志")
		}
		// 5.删除目标步骤之后的历史步骤信息
		sql = `DELETE FROM tb_wf_approve_step_history WHERE wf_approve_no=? AND fk_wf_approve_step_current_id IN (?)`
		if err = w.Exec(sql, targetStep.WfApproveNo, afterStepIds).Error; err != nil {
			return errors.New("删除目标步骤之后的历史步骤信息出错，请联系管理员排查日志")
		}
		// 6.删除目标步骤之后的审批人信息
		sql = `DELETE FROM tb_wf_approve_step_current_join_users WHERE fk_wf_approve_step_current_id IN (?)`
		if err = w.Exec(sql, afterStepIds).Error; err != nil {
			return errors.New("删除目标步骤之后的审批人信息出错，请联系管理员排查日志")
		}
		// 7.删除目标步骤之后的当前步骤信息
		sql = `DELETE FROM tb_wf_approve_step_current WHERE wf_approve_no=? AND id IN (?)`
		if err = w.Exec(sql, targetStep.WfApproveNo, afterStepIds).Error; err != nil {
			return errors.New("删除目标步骤之后的当前步骤信息出错，请联系管理员排查日志")
		}

		if len(afterStepNodeIds) > 0 {
			// 8.只删除后续审批节点的状态记录，不再按状态表id范围删除，避免误删其他并行分支
			sql = `DELETE FROM tb_wf_approve_node_line_status_params WHERE approve_no=? AND ele_id IN (?)`
			if err = w.Exec(sql, targetStep.WfApproveNo, afterStepNodeIds).Error; err != nil {
				return errors.New("删除目标步骤之后的审批节点状态记录出错，请联系管理员排查日志")
			}
		}
	}

	// 9.使用流程启动时保存的模板，解析目标节点及后续审批节点向后(next方向)的连接线。
	// 目标节点重新审批后，其原有出线状态也必须清除；但目标节点自身状态不在这里删除，后续会重新置为passing。
	lineNodeIds := make([]string, 0, len(afterStepNodeIds)+1)
	if targetStep.WfCurNodeId != "" {
		lineNodeIds = append(lineNodeIds, targetStep.WfCurNodeId)
	}
	lineNodeIds = append(lineNodeIds, afterStepNodeIds...)
	if len(lineNodeIds) > 0 {
		var graphInfo struct {
			WfGraph   string
			WfNodeSet string
		}
		sql = `SELECT wf_graph,wf_node_set FROM tb_wf_approve_step_current_rela_full_graph WHERE wf_approve_no=? LIMIT 1`
		if err = w.Raw(sql, targetStep.WfApproveNo).First(&graphInfo).Error; err != nil || graphInfo.WfGraph == "" {
			return errors.New("查询流程启动时保存的审批图信息失败，无法清理连接线状态")
		}
		graph, _, parseErr := GetWfDesignGraphAndEleEventAllData(graphInfo.WfGraph, graphInfo.WfNodeSet)
		if parseErr != nil {
			return errors.New("解析流程启动时保存的审批图信息失败，无法清理连接线状态")
		}
		lineNodeIdMap := make(map[string]struct{}, len(lineNodeIds))
		for _, nodeId := range lineNodeIds {
			lineNodeIdMap[nodeId] = struct{}{}
		}
		needDelLinesNext := make([]string, 0)
		lineIdMap := make(map[string]struct{})
		for _, node := range graph.Nodes {
			if _, exists := lineNodeIdMap[node.ID]; !exists {
				continue
			}
			for _, lineId := range node.Properties.LinesNext {
				// 状态表中的连接线ele_id不带polyline前缀
				lineId = strings.TrimPrefix(lineId, "polyline")
				if lineId == "" {
					continue
				}
				if _, exists := lineIdMap[lineId]; exists {
					continue
				}
				lineIdMap[lineId] = struct{}{}
				needDelLinesNext = append(needDelLinesNext, lineId)
			}
		}
		if len(needDelLinesNext) > 0 {
			sql = `DELETE FROM tb_wf_approve_node_line_status_params WHERE approve_no=? AND ele_id IN (?)`
			if err = w.Exec(sql, targetStep.WfApproveNo, needDelLinesNext).Error; err != nil {
				return errors.New("删除目标节点及后续步骤的审批连接线状态记录出错，请联系管理员排查日志")
			}
		}
	}

	// 10.目标节点重新变更为进行中状态，保持审批图状态与干预结果一致
	var lastStatusId int64
	sql = `SELECT id FROM tb_wf_approve_node_line_status_params WHERE ele_id=? AND approve_no=? ORDER BY id DESC LIMIT 1`
	_ = w.Raw(sql, targetStep.WfCurNodeId, targetStep.WfApproveNo).First(&lastStatusId)
	if lastStatusId > 0 {
		sql = `UPDATE tb_wf_approve_node_line_status_params SET status='passing' WHERE id=?`
		if err = w.Exec(sql, lastStatusId).Error; err != nil {
			return errors.New("更新目标节点审批图状态出错，请联系管理员排查日志")
		}
	}
	// 同步运行态流程图的状态，避免被删除的节点、连线在页面渲染时产生颜色残留
	if err = w.syncWfGraphStatusByStatusTable(targetStep.WfApproveNo); err != nil {
		return err
	}

	return nil
}

// 保存当前步骤审批人(流程干预专用)
// 与 insertCurrentApproveUser 的区别：审批人的审核状态不再统一按未审核插入，而是保留前端提交的审批状态(status)
// @currentApproveStepId 当前审批步骤表 tb_wf_approve_step_current 的id
// @finalNodeJoinUserIds 排序去重后的审批人id串，例如：1,13
// @joinUsers 前端提交的审批人列表(审批人id+审批状态)
func (w *WfApproveActionModel) insertCurrentApproveUserForIntervention(currentApproveStepId int, finalNodeJoinUserIds string, joinUsers []data_type.WfStepJoinUsers) (err error) {
	// 审批人id => 前端指定的审批状态
	userStatusMap := make(map[int]int, len(joinUsers))
	for _, item := range joinUsers {
		userStatusMap[item.UserId] = item.Status
	}

	// 按照 tb_users.wf_priority 排序获取最终审批人(与 insertCurrentApproveUser 保持一致)
	tmpApproveUserList := []NodeJoinUsers{}
	sql := `SELECT a.id,a.user_name,a.real_name FROM tb_users a WHERE FIND_IN_SET(a.id,?) ORDER BY a.wf_priority DESC`
	if err = w.Raw(sql, finalNodeJoinUserIds).Find(&tmpApproveUserList).Error; err != nil {
		return
	}
	// 插入审批人时，wf_priority 从 tb_users 同名字段关联查询写入，保证后续按优先级排序展示、重算审批人时顺序正确
	sql = `
	INSERT INTO tb_wf_approve_step_current_join_users (fk_wf_approve_step_current_id,fk_join_users_id,wf_priority,status)
	SELECT ?,a.id,a.wf_priority,? FROM tb_users a WHERE a.id=?
	`
	for _, item := range tmpApproveUserList {
		if err = w.Exec(sql, currentApproveStepId, userStatusMap[item.Id], item.Id).Error; err != nil {
			return
		}
	}

	return nil
}
