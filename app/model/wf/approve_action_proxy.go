package wf

import (
	"fmt"
	"ginskeleton/app/global/variable"
)

// 为流程审批设置代理人
// 需求清单：
// 1、当用户通过界面设置了代理人，那么需要将正在审批的流程步骤相关的未审批人全部修改为代理人。
// 2、对于新的流程，根据已有的流程审批逻辑，解析出审批人以后，使用代理人进行替换，并备注"本次审批由代理人负责"。

// SetProxyUser 用户设置了代理人以后，将所有正在审批的流程步骤中原始用户的未审批记录全部替换为代理人(需求1)
// 涉及数据表：tb_wf_approve_step_current(当前步骤)、tb_wf_approve_step_current_join_users(当前步骤审批人)
// @param userId 原始待审批用户id
// @param proxyUserId 代理人id
// @return 是否成功
func (w *WfApproveActionModel) SetProxyUser(userId, proxyUserId int) bool {
	// 参数校验：用户id非法、代理人id非法、不能给自己设置代理
	if userId <= 0 || proxyUserId <= 0 || userId == proxyUserId {
		return false
	}

	// 1.查询所有进行中、且原始用户参与审批的流程步骤(排除结束节点)
	// tb_wf_approve_step_current.status: 0=已失效(已审批完成)、1=有效/待审批(进行中)
	sql := `
	SELECT   a.id  
	FROM   tb_wf_approve_step_current  a  
	WHERE   a.status=1  AND   FIND_IN_SET(?,a.approve_final_users)  AND  a.wf_node_type!='custom-stop'  
	ORDER  BY  a.id  ASC 
	`
	var stepIds []int64
	if err := w.Raw(sql, userId).Find(&stepIds).Error; err != nil {
		variable.ZapLog.Error(fmt.Sprintf("设置流程代理人：查询原始用户(%d)进行中的审批步骤出错 %s", userId, err.Error()))
		return false
	}

	// 代理备注：本次审批由代理人负责，fk_join_users_id——>代理人id
	remark := fmt.Sprintf("本次审批由代理人负责，%d——>%d", userId, proxyUserId)

	for _, stepId := range stepIds {
		// 2.原始用户在当前步骤必须存在未审批(status=0)的记录才需要替换，已审批完毕的步骤直接跳过
		var waitApproveCounts int64
		sql = `
		SELECT   COUNT(*)  
		FROM   tb_wf_approve_step_current_join_users  
		WHERE   fk_wf_approve_step_current_id=?  AND   fk_join_users_id=?  AND   status=0 
		`
		_ = w.Raw(sql, stepId, userId).First(&waitApproveCounts)
		if waitApproveCounts <= 0 {
			continue
		}

		// 3.检查代理人是否已经参与了当前步骤的审批
		var proxyJoinCounts int64 // 统计需要代理但是未审批的数据
		sql = `
		SELECT   COUNT(*)  as  counts
		FROM   tb_wf_approve_step_current_join_users
		WHERE   fk_wf_approve_step_current_id=?  AND   fk_join_users_id=?  AND   status=0
		`
		_ = w.Raw(sql, stepId, proxyUserId).First(&proxyJoinCounts)

		// 3. 将原始用户的未审批记录替换为代理人，同时在备注字段(remark)标记代理关系
		if proxyJoinCounts > 0 {
			sql = `
			UPDATE   tb_wf_approve_step_current_join_users  
			SET   fk_join_users_id=? ,  remark=? ,  updated_at=NOW()  
			WHERE   fk_wf_approve_step_current_id=?  AND   fk_join_users_id=?  AND   status=0 
			`
			if err := w.Exec(sql, proxyUserId, remark, stepId, userId).Error; err != nil {
				variable.ZapLog.Error(fmt.Sprintf("设置流程代理人：替换步骤(%d)审批人(%d——>%d)出错 %s", stepId, userId, proxyUserId, err.Error()))
				return false
			}

			// 4.重新聚合当前步骤的全部审批人(已审批+未审批)，回写 tb_wf_approve_step_current.approve_final_users
			var finalUsers string
			sql = `
		SELECT   IFNULL(GROUP_CONCAT(a.fk_join_users_id   ORDER   BY   a.wf_priority  DESC,  a.id  ASC  SEPARATOR  ','),'')  AS  approve_final_users  
		FROM   tb_wf_approve_step_current_join_users  a  
		WHERE   a.fk_wf_approve_step_current_id=?  
		`
			_ = w.Raw(sql, stepId).First(&finalUsers)
			sql = `
		UPDATE   tb_wf_approve_step_current   
		SET   approve_final_users=? ,  updated_at=NOW()  
		WHERE   id=? 
		`
			if err := w.Exec(sql, finalUsers, stepId).Error; err != nil {
				variable.ZapLog.Error(fmt.Sprintf("设置流程代理人：更新步骤(%d)最终审批人出错 %s", stepId, err.Error()))
				return false
			}
		}

	}
	return true
}
