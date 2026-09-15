package wf

import (
	"errors"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
	"strings"

	"github.com/gin-gonic/gin"
)

// 本文件的主要功能——流程干预功能 - 适用于 admin等管理员对流程进行干预、审批节点跳转。
// 1、干预功能需求：
// 1、1 根据流程审批编号 - 查询该流程可以被干预的所有审批节点，相关sql如下，
// 1、2 干预功能具体描述——基于可以被干预的审批节点，由前端用户在节点选择，表示干预到哪个节点，二次查询接口，展示选中步骤的参与审批人信息，由前端用户自行修改干预后的审批人。
//
// SELECT
// a.id,a.fid,a.wf_title,a.wf_sub_title,a.wf_approve_no,a.wf_version,a.form_id_uuid,a.wf_node_type,
// a.wf_cur_node_id,a.wf_cur_node_title,a.approve_method,a.approve_final_users,a.status,a.created_at,a.updated_at
//  FROM tb_wf_approve_step_current a  where    a.wf_approve_no='wf-LeaveRequestForm-2026-0000023'   order  by a.fid  asc,  a.id asc ;
// # 查询当前步骤审批人列表——用于干预后重新指定(修改)相关的审批人，参数为表 tb_wf_approve_step_current 的id
// select  *  from   `tb_wf_approve_step_current_join_users`  a  WHERE  a.fk_wf_approve_step_current_id=91 ;

// 本次开发任务：
//1、后端开发3个接口：
// 1、1 根据前端传递的流程审批编号，例如：wf-LeaveRequestForm-2026-0000023 查询出本流程可用于被干预的审批节点信息。
// 1、2 根据前端选中步骤的id，查询已有的审批人信息，审批状态等，用于前端用户指定干预后的审批人。
// 1、3 干预确认接口——前端用户选中需要干预的步骤、指定该步骤重新参与的审批人信息，修改当前审批步骤表+对应的审批人表信息，当前步骤表tb_wf_approve_step_current，
// 只需要修改修改、审批方式、以及最终的审批人字段：approve_final_users， 该字段由前端用户传递的参数决定。
// 1、4 干预确认接口参数使用json方式一次性提交到后端。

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
// 3、审批节点B的相关审批人使用前端提交的人员覆盖：先删除B节点旧的审批人记录，再插入前端指定的审批人(未审批状态)。
// @userId 当前登录用户id，即执行干预操作的管理员id，主要用于记录操作日志
func (w *WfApproveActionModel) Intervention(ctx *gin.Context, userId int64) (err error) {
	tmpParams, isOk := ctx.MustGet(variable.SystemWfInterventionParamsKey).(data_type.InterventionParams)
	if !isOk {
		return errors.New("流程干预参数解析失败，请检查提交的参数")
	}

	// 1.审批人参数处理：去空格与首尾逗号，再按照 tb_users.wf_priority 排序+去重
	tmpParams.ApproveFinalUsers = strings.ReplaceAll(strings.TrimSpace(tmpParams.ApproveFinalUsers), " ", "")
	tmpParams.ApproveFinalUsers = strings.Trim(tmpParams.ApproveFinalUsers, ",")
	if tmpParams.ApproveFinalUsers == "" {
		return errors.New("干预后的审批人不能为空，请重新指定审批人")
	}
	finalApproveUserIds := w.sortAndDeduplicateUserIds(tmpParams.ApproveFinalUsers)
	if finalApproveUserIds == "" {
		return errors.New("指定的审批人在系统中不存在，请重新选择审批人")
	}

	// 2.校验被干预的审批步骤(目标节点B)是否存在、节点类型是否允许干预，同时获取流程编号(用于定位原进行中的节点A)
	var stepInfo struct {
		WfApproveNo string
		WfNodeType  string
	}
	sql := `SELECT wf_approve_no,wf_node_type FROM tb_wf_approve_step_current WHERE id=?`
	if err = w.Raw(sql, tmpParams.WfApproveStepCurrentId).First(&stepInfo).Error; err != nil || stepInfo.WfNodeType == "" {
		return errors.New("被干预的审批步骤不存在，请刷新页面后重试")
	}
	if stepInfo.WfNodeType == "custom-start" || stepInfo.WfNodeType == "custom-stop" {
		return errors.New("开始节点、结束节点不允许干预")
	}

	// 3.将本流程当前进行中(status=1)的审批节点(例如节点A)状态修改为已审批(status=0)
	//   注意：原节点的审批人记录(包含已审、未审状态)全部保留，不做任何修改、删除
	sql = `
	UPDATE tb_wf_approve_step_current
	SET status=0,updated_at=NOW()
	WHERE wf_approve_no=? AND status=1
	`
	if err = w.Exec(sql, stepInfo.WfApproveNo).Error; err != nil {
		return errors.New("更新原审批节点状态出错，请联系管理员排查日志")
	}

	// 4.将审批节点B的状态修改为进行中(status=1)，同时更新审批方式、最终审批人
	sql = `
	UPDATE tb_wf_approve_step_current
	SET approve_method=?,approve_final_users=?,status=1,updated_at=NOW()
	WHERE id=?
	`
	if err = w.Exec(sql, tmpParams.ApproveMethod, finalApproveUserIds, tmpParams.WfApproveStepCurrentId).Error; err != nil {
		return errors.New("更新当前审批步骤信息出错，请联系管理员排查日志")
	}

	// 5.审批节点B的相关审批人使用前端提交的人员覆盖：先删除旧的审批人记录
	sql = `DELETE FROM tb_wf_approve_step_current_join_users WHERE fk_wf_approve_step_current_id=?`
	if err = w.Exec(sql, tmpParams.WfApproveStepCurrentId).Error; err != nil {
		return errors.New("重置当前步骤审批人信息出错，请联系管理员排查日志")
	}
	// 6.插入前端指定的审批人(未审批状态)，复用 insertCurrentApproveUser
	if err = w.insertCurrentApproveUser(tmpParams.WfApproveStepCurrentId, finalApproveUserIds); err != nil {
		return errors.New("保存当前步骤审批人信息出错，请联系管理员排查日志")
	}

	variable.ZapLog.Sugar().Infof("流程干预：步骤id=%d,节点类型=%s,操作人=%d,审批方式=%d,最终审批人=%s",
		tmpParams.WfApproveStepCurrentId, stepInfo.WfNodeType, userId, tmpParams.ApproveMethod, finalApproveUserIds)
	return nil
}
