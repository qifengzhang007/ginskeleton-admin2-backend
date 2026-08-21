package wf

import (
	"errors"
	"fmt"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
	"strings"
)

// 审批动作 -  将需要执行的sql事件 - 严格按照动作顺序依次执行
// 一、提交动作WfAction(wfBeforeNext、 wfNext 、wfNextAfter、wfBack、wfSave)等，以下是 wfNext 的执行顺序:
// 1、提交节点绑定的 - sql事件
// 2、提交节点绑定的后置加签 - sql事件
// 3、提交节点的离开动作 - sql事件
// 4、提交节点连接线上的 - sql事件

// 二、退回动作(wfBack)的sql事件 - 严格按照以下顺序拆分执行：
// 1、退回节点绑定的 - sql事件
// 2、退回节点连接线上的 - sql事件

// 执行后台sql表达式
// @ApproveActionParams  请求参数
// @isOnlyExecNodeLeaveEvent 是否只执行离开节点的事件，真 =执行，假 =不执行(只执行type!=wfLeave 的sql表达式)
// 备注： 离开事件是在前面的全部逻辑执行完毕，最后调用的，因此sql也是在最后被执行的
// func (w *WfApproveActionModel) execSqlExpr(ApproveActionParams data_type.ApproveActionParams, isOnlyExecNodeLeaveEvent bool) (err error) {
// 	// 提交动作(wfNext)：sql事件按照固定顺序拆分执行
// 	// if ApproveActionParams.ApproveAction.WfAction == "wfNext" {
// 	// 	// 执行 wfNext 函数的前2个事件
// 	// 	err = w.execWfNextSqlExpr(ApproveActionParams)
// 	// 	if err != nil {
// 	// 		return err
// 	// 	}
// 	// 	// 顺序3：提交节点的离开动作 - sql事件
// 	// 	if err = w.isOnlyExecNodeLeaveEvent(item.SqlCodeReplaced, "event-type=wfLeave"); err != nil {
// 	// 		return err
// 	// 	}
// 	// }
// 	// 其他动作：暂时保留原有逻辑（不区分顺序）
// 	// for _, item := range ApproveActionParams.SqlExpr {

// 	// 	if isOnlyExecNodeLeaveEvent {
// 	// 		//  只执行node的离开事件的sql表达式
// 	// 		if item.Type == "wfLeave" {
// 	// 			if err = w.execOneSqlEvent(item.SqlCodeReplaced, "event-type=wfLeave"); err != nil {
// 	// 				return err
// 	// 			}
// 	// 		}
// 	// 	} else {
// 	// 		//  执行审批节点的非离开事件的sql表达式
// 	// 		if item.Type != "wfLeave" {
// 	// 			if err = w.execOneSqlEvent(item.SqlCodeReplaced, "event-type!=wfLeave"); err != nil {
// 	// 				return err
// 	// 			}
// 	// 		}
// 	// 	}

// 	// }
// 	return nil
// }

// 事件执行策略调度(用于节点的提交、提交后置加签、退回动作)
func (w *WfApproveActionModel) execSqlExprDispatch(approveActionParams data_type.ApproveActionParams) (err error) {

	switch approveActionParams.ApproveAction.WfAction {
	case "wfNext", "wfNextAfter":
		// 执行 wfNext 函数的前2个事件
		return w.execWfNextSqlExpr(approveActionParams)
	case "wfBack":
		// 退回事件请参考函数 execSqlExprDispatchForLeave -> execWfBackLeaveAndPolylineEvent
		// 因为退回是一次性的，所以放置在离开事件函数中
	default:
	}
	return nil
}

// 事件执行策略调度 -  当节点提交、退回，离开本节点时，执行离开节点的sql事件
// 注意：离开本节点的判断依据为为当前节点的审批人是最后一个
func (w *WfApproveActionModel) execSqlExprDispatchForLeave(approveActionParams data_type.ApproveActionParams) (err error) {
	fmt.Println("approveActionParams:", approveActionParams.ApproveAction.WfAction)
	switch approveActionParams.ApproveAction.WfAction {
	case "wfNext", "wfNextAfter":
		// 执行 wfNext 函数的前2个事件
		fmt.Println("节点离开事件 - 连接线事件开始执行:")
		return w.execWfNextLeaveAndPolylineEvent(approveActionParams)
	case "wfBack":
		return w.execWfBackLeaveAndPolylineEvent(approveActionParams)

	default:
	}
	return nil
}

// 顺序1、2 在审批主逻辑之前执行（isOnlyExecNodeLeaveEvent=false）；
func (w *WfApproveActionModel) execWfNextSqlExpr(approveActionParams data_type.ApproveActionParams) (err error) {
	// 顺序1：提交节点绑定的 - sql事件（仅 wfNext，加签后置事件在顺序2单独执行，避免重复执行）
	for _, item := range approveActionParams.SqlExpr {
		if item.Type == "wfNext" && !strings.HasPrefix(item.EleId, "polyline") {
			if err = w.execOneSqlEvent(item.SqlCodeReplaced, "event-type=wfNext(node)"); err != nil {
				return err
			}
		}
	}
	// 只有加签之后的提交，才能继续执行加签后置的sql事件
	if approveActionParams.ApproveAction.WfAction == "wfNextAfter" {
		// 顺序2：提交节点绑定的后置加签 - sql事件（排除连接线，连接线上的加签事件由 execWfNextPolylineEvent 执行）
		for _, item := range approveActionParams.SqlExpr {
			if item.Type == "wfNextAfter" && !strings.HasPrefix(item.EleId, "polyline") {
				if err = w.execOneSqlEvent(item.SqlCodeReplaced, "event-type=wfNextAfter"); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// 离开审批节点的事件、以及审批节点的连接线事件(离开节点事件执行ok才执行连接线事件)
// 3、提交节点的离开动作 - sql事件（type=wfLeave，最后一位审批人提交时才触发）
// 注意： 离开事件只针对 wfNext、wfNextAfter 两个动作有效，其他动作不执行
func (w *WfApproveActionModel) execWfNextLeaveAndPolylineEvent(approveActionParams data_type.ApproveActionParams) (err error) {
	// 顺序3：提交节点的离开动作 - sql事件
	for _, item := range approveActionParams.SqlExpr {
		if item.Type == "wfLeave" {
			if err = w.execOneSqlEvent(item.SqlCodeReplaced, "event-type=wfLeave"); err != nil {
				return err
			} else {
				// 离开节点sql执行为真，那么继续执行连接线上的sql语句
				return w.execWfNextPolylineEvent(approveActionParams)
			}
		}
	}
	return nil
}

// 4、审批节点连接线上的 - sql事件（type=wfNext、wfBack 且绑定在连接线上，即 eleId 以 polyline 开头）
func (w *WfApproveActionModel) execWfNextPolylineEvent(approveActionParams data_type.ApproveActionParams) (err error) {
	for _, item := range approveActionParams.SqlExpr {
		if (item.Type == "wfNext" || item.Type == "wfNextAfter") && strings.HasPrefix(item.EleId, "polyline") {
			if err = w.execOneSqlEvent(item.SqlCodeReplaced, "event-type=wfNext(polyline)"); err != nil {
				return err
			}
		}
	}
	return nil
}

// 二、【退回场景】 - 执行sq顺序
func (w *WfApproveActionModel) execWfBackLeaveAndPolylineEvent(approveActionParams data_type.ApproveActionParams) (err error) {
	// 顺序1：退回节点绑定的 - sql事件
	for _, item := range approveActionParams.SqlExpr {
		if item.Type == "wfBack" && !strings.HasPrefix(item.EleId, "polyline") {
			if err = w.execOneSqlEvent(item.SqlCodeReplaced, "event-type=wfBack(node)"); err != nil {
				return err
			}
		}
	}
	// 顺序2：退回节点连接线上的 - sql事件
	for _, item := range approveActionParams.SqlExpr {
		if item.Type == "wfBack" && strings.HasPrefix(item.EleId, "polyline") {
			if err = w.execOneSqlEvent(item.SqlCodeReplaced, "event-type=wfBack(polyline)"); err != nil {
				return err
			}
		}
	}
	return nil
}

// execOneSqlEvent 执行单条sql事件（内部按 ; 分割为多条sql依次执行）
func (w *WfApproveActionModel) execOneSqlEvent(sqlCodeReplaced, eventDesc string) (err error) {
	sqlSplit := strings.Split(sqlCodeReplaced, ";")
	for _, sql := range sqlSplit {
		if len(sql) > 5 {
			if err = w.Debug().Exec(sql).Error; err != nil {
				return errors.New("后台执行sql表达式出错(" + eventDesc + ")，请联系管理员排查日志")
			}
		}
	}
	return nil
}
