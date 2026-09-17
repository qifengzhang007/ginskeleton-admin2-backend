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
// 参数约定：userId 必须是原始审批人id；preProxyUserId 为上一次设置的代理人id(0=之前从未设置过)；
// proxyUserId 为新的代理人id，传 0 表示取消代理(还原为原始审批用户)
// 明细行定位条件严格按操作场景区分，杜绝误伤：
// 1、首次设置代理(preProxyUserId=0)：只命中原始审批人本人的未代理明细行(cur_join_user_is_proxy=0)；
// 2、取消代理(preProxyUserId>0 且 proxyUserId=0)、变更代理(preProxyUserId>0 且 proxyUserId>0)：
//
//	只命中 cur_join_user_is_proxy=1 且 remark 中记录了「;原始审批人id>」流转的明细行。
//	上一次代理人自己的正常待办(cur_join_user_is_proxy=0)绝不能被还原/替换；
//	其他原始审批人设置的代理行(remark 中不含本原始审批人的流转记录)同样不会被误伤
//	(上一次代理人可能同时是多个原始审批人的代理人，仅凭 fk_join_users_id 无法区分明细行来源于谁，必须依赖 remark 流转记录)
//
// 人员流转以「;原始审批人id>代理人id」全数字紧凑格式追加记录在明细行 remark 字段(与 insertCurrentApproveUser 保持一致)，
// 形如 ;45>78;45>90；取消代理时明细行完全还原为未代理状态，remark 同时被清空，不残留历史流转记录
// @param userId 原始待审批用户id
// @param preProxyUserId 上一次设置的代理人id，0 表示之前没有设置过代理人
// @param proxyUserId 代理审批人id，传 0 表示取消代理
// @return 是否成功
func (w *WfApproveActionModel) SetProxyUser(userId, preProxyUserId, proxyUserId int) bool {
	// 参数边界校验：
	// 1.userId<=0 无法定位原始审批人；2.代理人id不能为负数；3.自己不能代理自己；4.上一次代理人不能是原始审批人本人
	if userId <= 0 || proxyUserId < 0 || userId == proxyUserId || preProxyUserId < 0 || userId == preProxyUserId {
		return false
	}
	// 代理人没有发生变化(例如：之前未设置代理人、本次也未设置)，无需处理，避免产生无意义的流转记录
	if preProxyUserId == proxyUserId {
		return true
	}

	// 取消代理：明细还原为原始审批人，代理标记归零、remark 清空(明细行完全还原为未代理状态)；
	// 设置/变更代理：明细替换为代理人，代理标记置1
	targetUserId, isProxy := proxyUserId, 1
	if proxyUserId == 0 {
		targetUserId, isProxy = userId, 0
	}
	// 人员流转记录：统一使用「;原始审批人id>代理人id」的全数字紧凑格式追加到 remark，
	// 不使用中文作为 sql 的匹配条件，同时也便于多次代理时逐级回溯流转过程；
	// 该格式同时是取消/变更代理时回溯定位明细行的匹配依据，必须与 insertCurrentApproveUser 写入的格式保持一致
	remarkFlow := fmt.Sprintf(";%d>%d", userId, proxyUserId)

	// 明细行定位条件(只处理未审批的记录)，按操作场景严格区分：
	// 场景1 首次设置代理(preProxyUserId=0)：命中原始审批人本人的未代理明细行；
	// 场景2 取消代理 / 场景3 变更代理(preProxyUserId>0)：命中原始审批人产生的代理明细行(cur_join_user_is_proxy=1
	// 且 remark 中已存在「;原始审批人id>」流转记录，此时 fk_join_users_id 保存的是上一次设置进去的代理人，
	// 无法直接使用 id 匹配)
	var userWhere string
	if preProxyUserId == 0 {
		userWhere = ` ( a.fk_join_users_id=?  AND  a.cur_join_user_is_proxy=0 ) `
	} else {
		userWhere = ` ( a.cur_join_user_is_proxy=1  AND  a.remark  LIKE  CONCAT('%;',?,'>%') ) `
	}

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
	if err := w.Raw(sql, userId).Find(&stepIds).Error; err != nil {
		variable.ZapLog.Error(fmt.Sprintf("设置流程代理人：查询原始用户(%d)进行中的审批步骤出错 %s", userId, err.Error()))
		return false
	}
	if len(stepIds) == 0 {
		return true
	}

	// 2.一次性替换全部命中明细，remark 的处理方式按场景严格区分：
	// 设置/变更代理：明细替换为代理人并置代理标记，同时在 remark 追加人员流转记录；
	// 取消代理：明细还原为原始审批人、清除代理标记并清空 remark(明细行完全还原为未代理状态，不残留历史流转记录)
	// 只处理未审批(status=0)的记录，已审批完毕的记录不做修改
	var updateArgs []interface{}
	if proxyUserId == 0 {
		sql = `
	UPDATE   tb_wf_approve_step_current_join_users  a  
	INNER  JOIN  tb_wf_approve_step_current  b  ON  b.id=a.fk_wf_approve_step_current_id  
	SET   a.fk_join_users_id=? ,  a.cur_join_user_is_proxy=? ,  a.remark='' ,  a.updated_at=NOW()  
	WHERE   b.status=1  AND  b.wf_node_type!='custom-stop'  AND  a.status=0  AND  ` + userWhere
		updateArgs = []interface{}{targetUserId, isProxy, userId}
	} else {
		sql = `
	UPDATE   tb_wf_approve_step_current_join_users  a  
	INNER  JOIN  tb_wf_approve_step_current  b  ON  b.id=a.fk_wf_approve_step_current_id  
	SET   a.fk_join_users_id=? ,  a.cur_join_user_is_proxy=? ,  a.remark=CONCAT(IFNULL(a.remark,''),?) ,  a.updated_at=NOW()  
	WHERE   b.status=1  AND  b.wf_node_type!='custom-stop'  AND  a.status=0  AND  ` + userWhere
		updateArgs = []interface{}{targetUserId, isProxy, remarkFlow, userId}
	}
	if err := w.Exec(sql, updateArgs...).Error; err != nil {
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
