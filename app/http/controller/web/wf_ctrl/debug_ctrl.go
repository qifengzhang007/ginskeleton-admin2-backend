package wf_ctrl

import (
	"ginskeleton/app/model/wf"

	"github.com/gin-gonic/gin"
)

func Debug(ctx *gin.Context) {

	wf.CreateWfApproveActionFactory("").HanderTimerNodeForWfNext()

	// designItem := wf.CreateWfDesignInfoFactory("").One(11)

	// graph, eleEvent, _ := wf.GetWfDesignGraphAndEleEventAllData(designItem.WfGraph, designItem.WfNodeSet)

	// // 获取当前审批节点以及连接线上绑定的事件
	// sqlEvent := wf.GetAllSqlEcentByNodeId("wfNext", "00290430-e8af-45f4-b715-52c3787c6869", graph, eleEvent)
	// _, lines := wf.GetApproveNodeLinesByNodeId("wfNext", "00290430-e8af-45f4-b715-52c3787c6869", graph)
	// for _, item := range lines {
	// 	lineSqlEvent := wf.GetAllSqlEcentByNodeId("wfNext", item, graph, eleEvent)
	// 	sqlEvent = append(sqlEvent, lineSqlEvent...)
	// }

	// sqlEvent2 := wf.GetAllSqlEcentByNodeId("wfBack", "00290430-e8af-45f4-b715-52c3787c6869", graph, eleEvent)
	// _, lines = wf.GetApproveNodeLinesByNodeId("wfBack", "00290430-e8af-45f4-b715-52c3787c6869", graph)
	// for _, item := range lines {
	// 	lineSqlEvent2 := wf.GetAllSqlEcentByNodeId("wfBack", item, graph, eleEvent)
	// 	sqlEvent2 = append(sqlEvent2, lineSqlEvent2...)
	// }

	// response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": 2, "wf_action": "wfNext", "sqlNextEvent": sqlEvent, "sqlBackEvent": sqlEvent2})

}
