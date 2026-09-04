package wf

import (
	"ginskeleton/app/global/variable"

	"go.uber.org/zap"
)

// 定时节点  - 自动提交动作(wfNext)
// 1、从当前流程审批表中提取未审批结束的定时节点
// 2、后台根据步骤表中的流程编号 - 查询流程设计图、事件信息
// 3、后台驱动流程审批，执行到下一个节点

func (w *WfApproveActionModel) HanderTimerNodeForWfNext() {
	autoCommitAction := "wfNext"
	// 查询当前步骤中待处理的定时节点
	sql := `
	SELECT  
	a.id,a.fid,a.wf_title,a.wf_sub_title,a.wf_approve_no,
	SUBSTRING_INDEX(SUBSTRING_INDEX(a.wf_approve_no, '-', 2), '-', -1) AS wf_page_code  ,
	a.form_id_uuid,a.wf_node_type,a.wf_cur_node_id,a.wf_cur_node_title,a.approve_method,
	(CASE a.approve_method WHEN  1 THEN '单人单审' WHEN 2 THEN '多人单审' WHEN 3 THEN '多人并审' WHEN 4 THEN '多人串审' ELSE '未知审批方式' END) AS approve_method_name,
	a.approve_set_user_list
	from  tb_wf_approve_step_current  a  
	where   
	a.status=1 AND  a.wf_node_type='custom-timer'  
	`
	var curStepTimerNodeList []TimerNode
	w.Raw(sql).Find(&curStepTimerNodeList)
	if len(curStepTimerNodeList) > 0 {
		wfDesignM := CreateWfDesignInfoFactory("")
		for _, item := range curStepTimerNodeList {
			variable.ZapLog.Info("当前步骤表数据：", zap.Any("item", item))
			designItem := wfDesignM.OneByPageCode(item.WfPageCode) // 查询当前步骤的流程设计图、事件信息
			//后台解析流程图、事件信息
			graph, eleEvent, _ := GetWfDesignGraphAndEleEventAllData(designItem.WfGraph, designItem.WfNodeSet)
			sqlEvent := GetAllSqlEventByNodeId(autoCommitAction, item.WfCurNodeId, graph, eleEvent)
			_, lines := GetApproveNodeLinesByNodeId(autoCommitAction, item.WfCurNodeId, graph)
			for _, item := range lines {
				lineSqlEvent := GetAllSqlEventByNodeId(autoCommitAction, item, graph, eleEvent)
				sqlEvent = append(sqlEvent, lineSqlEvent...)
			}

			// 基于当前审批节点 + 相关的连接线 - 执行sql事件
			for _, sql := range sqlEvent {
				variable.ZapLog.Info("依次开始执行sql事件：", zap.Any("sql", sql))
			}
		}
	}

}
