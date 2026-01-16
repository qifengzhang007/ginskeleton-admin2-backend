package wf

import (
	"errors"
	"goskeleton/app/global/variable"
	"goskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
	"goskeleton/app/model"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func CreateWfApproveActionFactory(sqlType string) *WfApproveActionModel {
	return &WfApproveActionModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

type WfApproveActionModel struct {
	model.BaseModel
}

func (w *WfApproveActionModel) TableName() string {
	return ""
}

// 1.根据审批流程id查询当前审批信息
// @approveNo 为空时，表示开始审批节点 - 需要返回表单绑定的流程设计表数据
func (w *WfApproveActionModel) GetCurApproveStep(approveNo, formPageCode string, curUserId int64) (item WfStepItem) {
	sql := ""
	if approveNo == "" {
		sql = `
		SELECT  a.*,b.real_name  AS   fk_add_user_name,? as  wf_approve_no
		FROM   tb_wf_design_info a  LEFT  JOIN  tb_users  b ON  a.fk_add_user_id=b.id
		WHERE    a.page_code=?  AND  a.status=1 
		AND  a.fk_add_user_id=b.id 
		ORDER   BY a.wf_version  DESC, a.updated_at  DESC  LIMIT  1
		`
		w.Raw(sql, approveNo, formPageCode).First(&item)
	} else {
		sql = `
		SELECT  
		a.wf_node_type,a.wf_cur_node_id,a.wf_cur_node_title,
		(case  a.approve_method  when 1 then  '单人单审'  when 2 then '多人单审'  when 3 then  '多人并审'  when  4  then  '多人串审'  else '未知' end) as approve_method_name,
		b.*,c.real_name  AS   fk_add_user_name
		FROM   tb_wf_approve_step_current  a , tb_wf_approve_step_current_rela_full_graph b  , tb_users  c
		WHERE 
		FIND_IN_SET( c.id ,a.approve_final_users)  
		AND a.wf_approve_no=b.wf_approve_no
		AND   ?=c.id
		AND a.wf_approve_no=? 
		ORDER BY a.id  DESC 
		LIMIT  1
		`
		w.Debug().Raw(sql, curUserId, approveNo).First(&item)
	}
	return
}

// 2.审批流程 - 前执行相关的表达式(条件判断、sql执行等)
func (w *WfApproveActionModel) WfActionBefore(approveNo string) {
	// 1.解析相关的审批人

	// 2.执行相关的sql语句

	//3.最终返回： 真、假
}

// 2.审批流程(提交、退回、保存等操作)
func (w *WfApproveActionModel) WfAction(ctx *gin.Context, userId int64) (err error) {
	ApproveActionParams, isOk := ctx.MustGet(variable.SystemWfActionParamsKey).(data_type.ApproveActionParams)
	if isOk {

		variable.ZapLog.Sugar().Infof("审批动作参数：%#+v", ApproveActionParams)
		var wfApproveNo string // 工作流编号，启发人提交的流程没有编号，需要后台生成
		if ApproveActionParams.ApproveAction.WfApproveNo == "" {
			wfApproveNo = CreateWfNoRecordModel("").GetWfNo(ApproveActionParams.ApproveAction.PageCode)
			ApproveActionParams.ApproveAction.WfApproveNo = wfApproveNo
		}
		//针对不同的操作类型，执行不同的逻辑
		switch ApproveActionParams.ApproveAction.WfAction {
		// 提交操作
		case "wfNext":

			//将最终共用户记录在当前步骤审批表
			finalJoinApproveUserIds := w.getNextNodeApproveUserIds(ApproveActionParams)
			if finalJoinApproveUserIds == "" {
				return errors.New("下一个节点: " + ApproveActionParams.NextNodeApproveParams.WfNodeTitle + " 的审批人不能为空,请联系管理员设置")
			}
			// 执行后台sql表达式
			if err = w.execSqlExpr(ApproveActionParams); err != nil {
				return err
			}
			// 记录当前步骤信息
			var currentlastId int64 = 0
			if err, currentlastId = w.insertCurrentApproveStep(ApproveActionParams, finalJoinApproveUserIds); err != nil {
				return err
			} else {
				if err = w.insertCurrentApproveUser(currentlastId, finalJoinApproveUserIds); err != nil {
					return err
				}
			}
			//记录历史步骤信息
			if err = w.insertApproveStepHistory(ApproveActionParams, userId); err != nil {
				return err
			}
			//  记录当前流程的图数据 CurrentWfGraphData
			if err = w.insertCurrentWfGraphData(currentlastId, ApproveActionParams); err != nil {
				return err
			}

			// 退回操作
		case "wfBack":

			// 保存操作
		case "wfSave":

		default:

		}
	}
	return nil
}

// 通过岗位id获取岗位下的所有用户
func (w *WfApproveActionModel) getUsersByPostIds(postIds string) (userList []NodeJoinUsers) {
	sql := `
	SELECT DISTINCT a.id,a.user_name,a.real_name FROM  tb_users a  LEFT JOIN  tb_auth_post_members b ON a.id=b.fr_user_id
	WHERE  FIND_IN_SET(b.id,?)
	`
	w.Debug().Raw(sql, postIds).Find(&userList)
	return
}

// 通过sql表达式获取用户
func (w *WfApproveActionModel) getUsersBySqlExpr(sqlExpr string) (userList []NodeJoinUsers) {
	// 必须是 select 开头
	if strings.HasPrefix(sqlExpr, "SELECT") || strings.HasPrefix(sqlExpr, "select") {
		w.Debug().Raw(sqlExpr).Find(&userList)
	}
	return
}

// 查找下一个节点的审批人ids
func (w *WfApproveActionModel) getNextNodeApproveUserIds(ApproveActionParams data_type.ApproveActionParams) (finalJoinApproveUserIds string) {
	var nextNodeJoinUserList []NodeJoinUsers
	// 首先处理下一个节点参与人 - 必须保证下一个节点参与人不能为空
	if len(ApproveActionParams.NextNodeApproveParams.ApproveSetUserList) > 0 {
		for _, item := range ApproveActionParams.NextNodeApproveParams.ApproveSetUserList {
			nextNodeJoinUserList = append(nextNodeJoinUserList, NodeJoinUsers{
				Id:       item.Id,
				UserName: item.UserName,
				RealName: item.RealName,
			})
		}
	}
	// 通过角色(岗位找人)
	var postIds = ""
	for _, item := range ApproveActionParams.NextNodeApproveParams.ApproveSetPostList {
		postIds += strconv.Itoa(item.Id) + ","
	}
	postRelaUsers := w.getUsersByPostIds(postIds)
	for _, item := range postRelaUsers {
		nextNodeJoinUserList = append(nextNodeJoinUserList, NodeJoinUsers{
			Id:       item.Id,
			UserName: item.UserName,
			RealName: item.RealName,
		})
	}
	// 通过sql表达式找人
	postRelaUsers = w.getUsersBySqlExpr(ApproveActionParams.NextNodeApproveParams.ApproveFindUserBySqlExprReplaced)
	for _, item := range postRelaUsers {
		nextNodeJoinUserList = append(nextNodeJoinUserList, NodeJoinUsers{
			Id:       item.Id,
			UserName: item.UserName,
			RealName: item.RealName,
		})
	}
	variable.ZapLog.Sugar().Infof("最终的用户(非排除前)：%#+v", nextNodeJoinUserList)
	// 最后删除配置项中的排除用户
	for _, item := range nextNodeJoinUserList {
		for _, excludeUser := range ApproveActionParams.NextNodeApproveParams.ExcludeUsers {
			if excludeUser.Id != item.Id {
				finalJoinApproveUserIds += strconv.Itoa(item.Id) + ","
			}
		}
	}
	finalJoinApproveUserIds = strings.TrimRight(finalJoinApproveUserIds, ",")
	// 最终的用户
	return finalJoinApproveUserIds
}

// 执行后台sql表达式
func (w *WfApproveActionModel) execSqlExpr(ApproveActionParams data_type.ApproveActionParams) (err error) {
	for _, item := range ApproveActionParams.SqlExpr {
		if err = w.Raw(item.SqlCodeReplaced).Error; err != nil {
			return errors.New("后台执行sql表达式出错，请联系管理员排查日志")
		}
	}
	return nil
}

// 将审批的当前步骤记录
func (w *WfApproveActionModel) insertCurrentApproveStep(ApproveActionParams data_type.ApproveActionParams, finalJoinApproveUserIds string) (err error, lastId int64) {
	sql := `
INSERT INTO tb_wf_approve_step_current (wf_approve_no,wf_node_type,wf_cur_node_id,wf_cur_node_title,fk_wf_design_info_id,approve_method,approve_set_user_list,approve_set_post_list,
                                        approve_find_user_by_sql_expr,approve_find_user_by_sql_expr_replaced,exclude_users,approve_final_users)
values (?,?,?,?,?,?,?,?,?,?,?,?)
`
	var tmpApproveSetUserList = ""
	// 处理下一个节点参与人 - 必须保证下一个节点参与人不能为空
	for _, item := range ApproveActionParams.NextNodeApproveParams.ApproveSetUserList {
		tmpApproveSetUserList += strconv.Itoa(item.Id) + ","
	}
	tmpApproveSetUserList = strings.TrimRight(tmpApproveSetUserList, ",")

	var tmpApproveSetPostList = ""
	// 处理下一个节点参与人 - 必须保证下一个节点参与人不能为空
	for _, item := range ApproveActionParams.NextNodeApproveParams.ApproveSetPostList {
		tmpApproveSetPostList += strconv.Itoa(item.Id) + ","
	}
	tmpApproveSetPostList = strings.TrimRight(tmpApproveSetPostList, ",")

	var tmpExcludeUsers = ""
	// 处理下一个节点参与人 - 必须保证下一个节点参与人不能为空
	for _, item := range ApproveActionParams.NextNodeApproveParams.ExcludeUsers {
		tmpExcludeUsers += strconv.Itoa(item.Id) + ","
	}
	tmpExcludeUsers = strings.TrimRight(tmpExcludeUsers, ",")

	err = w.Exec(sql, ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.NextNodeApproveParams.WfNodeType, ApproveActionParams.NextNodeApproveParams.WfNodeId,
		ApproveActionParams.NextNodeApproveParams.WfNodeTitle, ApproveActionParams.NextNodeApproveParams.FkWfDesignInfoId,
		ApproveActionParams.NextNodeApproveParams.ApproveMethod,
		tmpApproveSetUserList, tmpApproveSetPostList,
		ApproveActionParams.NextNodeApproveParams.ApproveFindUserBySqlExpr,
		ApproveActionParams.NextNodeApproveParams.ApproveFindUserBySqlExprReplaced,
		tmpExcludeUsers, finalJoinApproveUserIds).Error
	if err != nil {
		return errors.New("保存当前步骤信息出错，请联系管理员排查日志"), 0
	} else {
		sql = "select   last_insert_id() as lastId"
		err = w.Raw(sql).First(&lastId).Error
		if err != nil {
			return errors.New("保存当前步骤信息——>执行 select   last_insert_id() 出错，请联系管理员排查日志"), 0
		}
	}

	return nil, lastId
}

// 保存当前步骤审批人
func (w *WfApproveActionModel) insertCurrentApproveUser(currentApproveStepId int64, finalNodeJoinUserIds string) (err error) {
	tmpApproveUserList := []NodeJoinUsers{}

	sql := "select a.id,a.user_name,a.real_name  from  tb_users  a where   FIND_IN_SET(a.id,?)  order  by  a.wf_priority  DESC"
	err = w.Raw(sql, finalNodeJoinUserIds).Find(&tmpApproveUserList).Error
	if err != nil {
		return
	}
	sql = `
	INSERT INTO tb_wf_approve_step_current_join_users (fk_wf_approve_step_current_id,fk_join_users_id)
	VALUES (?,?)
	`
	for _, item := range tmpApproveUserList {
		err = w.Exec(sql, currentApproveStepId, item.Id).Error
		if err != nil {
			return
		}
	}

	return nil
}

// 将已经审批的步骤记录到历史表中
func (w *WfApproveActionModel) insertApproveStepHistory(ApproveActionParams data_type.ApproveActionParams, currentApproveUser int64) (err error) {
	sql := `
INSERT INTO tb_wf_approve_step_history (wf_approve_no,wf_node_type,wf_node_id,wf_cur_node_title,is_view,fk_approve_user_id,approve_action,approve_ideas)
values (?,?,?,?,?,?,?,?)
`
	err = w.Exec(sql, ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.ApproveAction.WfNodeType, ApproveActionParams.ApproveAction.WfNodeId,
		ApproveActionParams.ApproveAction.WfNodeTitle, 1, currentApproveUser,
		ApproveActionParams.ApproveAction.WfAction, ApproveActionParams.ApproveAction.ApproveIdeas).Error
	if err != nil {
		return errors.New("保存历史步骤信息出错，请联系管理员排查日志")
	}

	return nil
}

// 记录当前最新的流程图数据
func (w *WfApproveActionModel) insertCurrentWfGraphData(currentApproveStepId int64, ApproveActionParams data_type.ApproveActionParams) (err error) {
	sql := `
			select  id  from  tb_wf_approve_step_current_rela_full_graph  where  wf_approve_no=?  AND  fk_wf_approve_step_current_id=?
		`
	var lastId int64
	err = w.Raw(sql, ApproveActionParams.ApproveAction.WfApproveNo, currentApproveStepId).First(&lastId).Error
	if err != nil {
		return errors.New("查询当前最新的流程图数据出错，请联系管理员排查日志")
	} else {
		if lastId == 0 {
			sql = `
				INSERT INTO tb_wf_approve_step_current_rela_full_graph (fk_wf_approve_step_current_id,wf_approve_no,wf_graph,wf_node_set,wf_no,wf_name,wf_version,page_code)
				values (?,?,?,?,?,?,?,?)
				`
			err = w.Exec(sql, currentApproveStepId, ApproveActionParams.ApproveAction.WfApproveNo,
				ApproveActionParams.CurrentWfGraphData.WfGraph, ApproveActionParams.CurrentWfGraphData.WfNodeSet,
				ApproveActionParams.ApproveAction.WfNo, ApproveActionParams.ApproveAction.WfName, ApproveActionParams.ApproveAction.WfVersion,
				ApproveActionParams.ApproveAction.PageCode).Error
			if err != nil {
				return errors.New("保存当前最新的流程图数据出错，请联系管理员排查日志")
			}
		} else {
			// 多人串申、并审的时候存在多次修改操作
			sql = `
				UPDATE tb_wf_approve_step_current_rela_full_graph  
				SET wf_graph=?  
				WHERE wf_approve_no=?  and  fk_wf_approve_step_current_id=?
			`
			err = w.Exec(sql, ApproveActionParams.CurrentWfGraphData.WfGraph, ApproveActionParams.ApproveAction.WfApproveNo, currentApproveStepId).Error
			if err != nil {
				return errors.New("更新当前最新的流程图数据出错，请联系管理员排查日志")
			}
		}
	}

	return nil
}
