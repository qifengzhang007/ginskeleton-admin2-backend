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
// 参数约定：userId 必须是原始审批人id；proxyUserId 为新的代理人id，传 0 表示取消代理(还原为原始审批用户)
// 支持多次设置代理人(多次代理)，每次人员流转都以追加的方式记录在明细行 remark 字段，形如 ;45>78;45>90
// @param userId 原始待审批用户id
// @param proxyUserId 代理审批人id，传 0 表示取消代理
// @return 是否成功
func (w *WfApproveActionModel) SetProxyUser(userId, proxyUserId int) bool {
	// 参数边界校验：
	// 1.userId<=0 无法定位原始审批人；2.proxyUserId<0 代理人id非法；3.自己不能代理自己
	if userId <= 0 || proxyUserId < 0 || userId == proxyUserId {
		return false
	}

	// 取消代理：明细还原为原始审批人，代理标记归零；设置/变更代理：明细替换为代理人，代理标记置1
	targetUserId, isProxy := proxyUserId, 1
	if proxyUserId == 0 {
		targetUserId, isProxy = userId, 0
	}
	// 人员流转记录：统一使用「;原始审批人id>代理人id」的全数字格式追加到 remark，
	// 不使用中文作为 sql 的匹配条件，同时也便于多次代理时逐级回溯流转过程
	remarkFlow := fmt.Sprintf(";%d>%d", userId, proxyUserId)

	// 明细行定位条件(只处理未审批的记录)：
	// ① 原始审批人本人的明细行(cur_join_user_is_proxy=0)，首次设置代理人时命中；
	// ② remark 中已存在「;原始审批人id>」流转记录的明细行，多次设置/取消代理人时命中
	//    (此时 fk_join_users_id 保存的是上一次设置进去的代理人，无法直接使用 id 匹配)
	userWhere := ` ( ( a.fk_join_users_id=?  AND  a.cur_join_user_is_proxy=0 )  OR  a.remark  LIKE  CONCAT('%;',?,'>%') ) `

	// 1.查询所有进行中(排除结束节点)、且含有上述审批明细行的流程步骤
	// tb_wf_approve_step_current.status: 0=已失效(已审批完成)、1=有效/待审批(进行中)
	// tb_wf_approve_step_current_join_users.status: 0=未审核、1=已审核
	sql := `
	SELECT   DISTINCT  b.id  
	FROM   tb_wf_approve_step_current_join_users  a  
	INNER  JOIN  tb_wf_approve_step_current  b  ON  b.id=a.fk_wf_approve_step_current_id  
	WHERE   b.status=1  AND  b.wf_node_type!='custom-stop'  AND  a.status=0  AND  ` + userWhere + `  
	ORDER  BY  b.id  ASC 
	`
	var stepIds []int64
	if err := w.Raw(sql, userId, userId).Find(&stepIds).Error; err != nil {
		variable.ZapLog.Error(fmt.Sprintf("设置流程代理人：查询原始用户(%d)进行中的审批步骤出错 %s", userId, err.Error()))
		return false
	}
	if len(stepIds) == 0 {
		return true
	}

	// 2.一次性替换全部命中明细：设置/变更代理时替换为代理人并置代理标记，取消代理时还原为原始审批人并清除代理标记
	// 只处理未审批(status=0)的记录，已审批完毕的记录不做修改
	sql = `
	UPDATE   tb_wf_approve_step_current_join_users  a  
	INNER  JOIN  tb_wf_approve_step_current  b  ON  b.id=a.fk_wf_approve_step_current_id  
	SET   a.fk_join_users_id=? ,  a.cur_join_user_is_proxy=? ,  a.remark=CONCAT(IFNULL(a.remark,''),?) ,  a.updated_at=NOW()  
	WHERE   b.status=1  AND  b.wf_node_type!='custom-stop'  AND  a.status=0  AND  ` + userWhere
	if err := w.Exec(sql, targetUserId, isProxy, remarkFlow, userId, userId).Error; err != nil {
		variable.ZapLog.Error(fmt.Sprintf("设置流程代理人：替换用户(%d——>%d)的审批明细出错 %s", userId, targetUserId, err.Error()))
		return false
	}

	// 3.重新聚合受影响步骤的全部审批人(已审批+未审批)并去重，回写 tb_wf_approve_step_current.approve_final_users
	sql = `
	UPDATE   tb_wf_approve_step_current  c  
	SET   c.approve_final_users=(  
	        SELECT   IFNULL(GROUP_CONCAT(DISTINCT  u.fk_join_users_id   ORDER   BY   u.wf_priority  DESC,  u.id  ASC  SEPARATOR  ','),'')  
	        FROM   tb_wf_approve_step_current_join_users  u  
	        WHERE   u.fk_wf_approve_step_current_id=c.id  
	      ) ,  c.updated_at=NOW()  
	WHERE   c.id  IN  ? 
	`
	if err := w.Exec(sql, stepIds).Error; err != nil {
		variable.ZapLog.Error(fmt.Sprintf("设置流程代理人：更新用户(%d——>%d)关联步骤的最终审批人出错 %s", userId, targetUserId, err.Error()))
		return false
	}
	return true
}
