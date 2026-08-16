package wf

import (
	"errors"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
	"ginskeleton/app/model"
	"ginskeleton/app/utils/data_bind"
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

func (w *WfApproveActionModel) WfSaveCurrentStepV2(ctx *gin.Context) (err error) {
	var tmp WfSaveCurrentStep
	if err = data_bind.ShouldBindFormDataToModel(ctx, &tmp); err != nil {
		return
	} else {
		// 没有审批编号的保存，表示第一步起草节点
		if tmp.WfApproveNo == "" {
			sql := `
		insert  into  tb_wf_approve_step_current(
		fid,wf_title,wf_sub_title,wf_approve_no,wf_version,form_id_uuid,wf_node_type,wf_cur_node_id,wf_cur_node_title,approve_method,approve_final_users,mention_user_ids,status,approve_ideas
		)
		select   
		0,?,?,?,?,?,?,?,?,?,?,?,1,?
		  from    dual  where   not  exists (
		select  1  from  tb_wf_approve_step_current a  where a.wf_approve_no=?  and  wf_cur_node_id=?
		)
	`
			//1. 未提交流程 ，直接保存，需要生成流程编号
			wfApproveNo := CreateWfNoRecordModel("").GetWfNo(tmp.PageCode)
			err = w.Exec(sql, tmp.WfApproveTitle, tmp.WfCommitUserInfo, wfApproveNo, tmp.WfVersion, tmp.FormIdUuid, tmp.WfNodeType, tmp.WfNodeId, tmp.WfNodeTitle,
				tmp.ApproveMethod, tmp.WfCommitUserId, tmp.MentionUserIds, tmp.WfApproveIdeas, wfApproveNo, tmp.WfNodeId).Error
			if err != nil {
				return errors.New("保存流程出错，请联系管理员排查后台日志")
			}
			var lastIdForTbWfCurrent int64
			w.Raw("select  last_insert_id() as   lastId").First(&lastIdForTbWfCurrent)

			// 2. 保存流程模板数据
			sql = `
			select  id  from  tb_wf_approve_step_current_rela_full_graph  where  wf_approve_no=?  AND  wf_version=?
		`
			var lastId int64
			w.Raw(sql, wfApproveNo, tmp.WfVersion).First(&lastId)
			//  第一步存在多次点击保存按钮的情况， 需要判断没有记录的时候才能执行插入操作
			if lastId == 0 {
				sql = `
				INSERT INTO tb_wf_approve_step_current_rela_full_graph (wf_approve_no,wf_graph,wf_node_set,wf_no,wf_name,wf_version,page_code)
				select ?, a.wf_graph,a.wf_node_set,?,?,?,?  from    tb_wf_design_info  a  where   a.page_code=?  and   a.wf_version=?  
				`
				err = w.Exec(sql, wfApproveNo, tmp.WfNo, tmp.WfName, tmp.WfVersion, tmp.PageCode, tmp.PageCode, tmp.WfVersion).Error
				if err != nil {
					return errors.New("保存流程出错，请联系管理员排查后台日志")
				}
				//3. 插入起草节点相关的审批人(起草人)
				sql = `
				insert   into     tb_wf_approve_step_current_join_users  (  fk_wf_approve_step_current_id  ,  fk_join_users_id  ,  wf_priority  ,  status  )
				values( ?,?,1,0 )
				`
				err = w.Exec(sql, lastIdForTbWfCurrent, tmp.WfCommitUserId).Error
				if err != nil {
					return errors.New("保存流程出错，请联系管理员排查后台日志")
				}
			}
			// 4. 更新节点样式 - 开始节点（passing）
			sql = `
			insert   into    tb_wf_approve_node_line_status_params  (
			  approve_no  ,  node_type  ,  ele_id  ,  status  
			)
			values(?,?,?,'passing')
			`
			err = w.Exec(sql, wfApproveNo, tmp.WfNodeType, tmp.WfNodeId).Error
			if err != nil {
				return errors.New("保存流程出错，请联系管理员排查后台日志")
			}

		} else {
			// 保存时，存在流程编号，简单更新一下意见即可
			return w.wfSaveCurrentStep(tmp.WfApproveNo, tmp.PageCode, tmp.WfNodeId, tmp.WfApproveIdeas)
		}
	}

	return nil
}

func (w *WfApproveActionModel) wfSaveCurrentStep(approveNo, pageCode, wfCurNodeId, approveIdeas string) (err error) {
	// 1.更新当前审批步骤信息
	sql := `
	UPDATE  tb_wf_approve_step_current  SET  approve_ideas=?,updated_at=NOW()  WHERE  wf_approve_no=? AND  wf_cur_node_id=?
	`
	if err = w.Exec(sql, approveIdeas, approveNo, wfCurNodeId).Error; err != nil {
		return err
	}
	return nil
}

// 2.审批流程 - 前执行相关的表达式(条件判断、sql执行等)
func (w *WfApproveActionModel) updateCurrentApproveStepStatus(currentApproveStepId, status, approveUserId int) (err error) {
	if currentApproveStepId > 0 {
		// 先将当前步骤信息记录的参与审批的人状态修改为已审批
		sql := `
		update  tb_wf_approve_step_current_join_users  set  status=1  where  fk_wf_approve_step_current_id=? AND fk_join_users_id=?   
		`
		err = w.Exec(sql, currentApproveStepId, approveUserId).Error
		if err != nil {
			return errors.New("更新当前步骤审批人信息出错，请联系管理员排查日志")
		}

		sql = `
		UPDATE  tb_wf_approve_step_current  SET  status=?,updated_at=NOW()  WHERE  id=?
		`
		if err = w.Exec(sql, status, currentApproveStepId).Error; err != nil {
			return errors.New("更新当前审批步骤状态失败")
		}
	}

	return nil
}

// 2.审批流程(提交、退回、保存等操作)
// @userId  表示当前登录用户的id，即 操作人的 userid
func (w *WfApproveActionModel) WfAction(ctx *gin.Context, userId int64) (err error) {
	tmpApproveActionParams, isOk := ctx.MustGet(variable.SystemWfActionParamsKey).(data_type.ApproveActionParams)
	if isOk {
		var currentLastId = 0       // 当前步骤表插入数据后最新id
		var noApproveUserCounts = 0 // 当前步骤未审批的人员数量
		var wfApproveNo string      // 工作流编号，发起人首次提交的流程没有编号，需要后台生成

		tmpApproveActionParams.ApproveAction.AdditionUserIds = strings.TrimRight(tmpApproveActionParams.ApproveAction.AdditionUserIds, ",")

		if tmpApproveActionParams.ApproveAction.WfApproveNo == "" || tmpApproveActionParams.ApproveAction.WfApproveStepCurrentId == 0 {
			// 优先复用数据库已经存在的流程信息(同一个表单已经停留在开始节点、且状态为进行中的流程)
			// 场景：首次提交时，后续逻辑一旦中途出错(接口返回失败)，由于整个操作没有事务，开始节点已经写入数据库，
			//	但是流程编号回写业务表单的动作不会执行，前端拿不到流程编号，用户再次提交时编号仍然为空，
			//	如果直接生成新编号，就会插入第二个开始节点，出现 fid=0 重复的脏数据(同一个表单出现多个流程编号)
			if !w.reuseExistsApproveInfo(&tmpApproveActionParams) {
				// 首次生成流程编号
				wfApproveNo = CreateWfNoRecordModel("").GetWfNo(tmpApproveActionParams.ApproveAction.PageCode)
				tmpApproveActionParams.ApproveAction.WfApproveNo = wfApproveNo

				if err, currentLastId = w.insertStartNode(tmpApproveActionParams); err != nil {
					return err
				} else {
					// 首次插入开始节点到当前步骤表 - 成功后，设置当前步骤id
					tmpApproveActionParams.ApproveAction.WfApproveStepCurrentId = currentLastId
					//  开始节点 记录当前流程的图数据 CurrentWfGraphData
					if err = w.insertCurrentWfGraphData(tmpApproveActionParams); err != nil {
						return err
					}
				}
			}
		}

		// 提交流程时 - 可能存在加签(后置)的情况 - 需要在逻辑执行前处理相关的审批方式
		if len(tmpApproveActionParams.ApproveAction.AdditionUserIds) >= 1 && tmpApproveActionParams.ApproveAction.WfAction == "wfNext" {
			// 存在加签(后置)
			tmpApproveActionParams = w.commitAfterAddApproveUser(tmpApproveActionParams, userId)
		}

		//variable.ZapLog.Sugar().Infof("审批动作参数：%+v", tmpApproveActionParams)
		//针对不同的操作类型，执行不同的逻辑
		switch tmpApproveActionParams.ApproveAction.WfAction {
		// 提交操作
		case "wfNext", "wfBack":
			// 如果是退回操作 + 当前节点时开始节点，不允许退回
			if tmpApproveActionParams.ApproveAction.WfAction == "wfBack" && tmpApproveActionParams.ApproveAction.WfNodeType == "custom-start" {
				return errors.New("开始节点 - 无法继续退回")
			}
			if tmpApproveActionParams.ApproveAction.WfAction == "wfNext" && tmpApproveActionParams.ApproveAction.WfNodeType == "custom-stop" {
				return errors.New("结束节点 - 无法继续提交")
			}
			// 查找当前审批步骤未审批的参与人信息、人数
			curStepJoinUserInfoList, counts := w.getCurStepJoinUserInfo(tmpApproveActionParams.ApproveAction.WfApproveStepCurrentId)
			noApproveUserCounts = counts

			// 处理多人并审、多人串申的复杂场景
			// ApproveMethod 审批方式：
			// 1-单人单审，2-多人单审  单审场景不需要特殊处理
			// 3-多人并审，4-多人串审  // 需要特殊处理
			if tmpApproveActionParams.ApproveAction.WfAction == "wfNext" &&
				(tmpApproveActionParams.ApproveAction.ApproveMethod == 3 || tmpApproveActionParams.ApproveAction.ApproveMethod == 4) {
				// 1. 当前节点人操作行为 = 下一步(提交) + 多人并审(ApproveMethod=3)
				// 2. 首先检查下一步node参数是否已经在当前步骤存在，如果存在说明当前人不是第一个审批，那么只需要更新审核人表中的状态
				// 3. 如果存在，同时当前人已经是最后一个审批人，那么更新参与人表状态 - 程序继续下一步

				// len(list)  == 0 表示第一次提交，不需要处理
				// > 0 表示并审节点已经存在，需要逐个审批
				if len(curStepJoinUserInfoList) > 0 {
					var curUserIsJoinUser bool
					for _, item := range curStepJoinUserInfoList {
						// 3. 如果存在，同时当前人已经是最后一个审批人，那么更新参与人表状态 - 程序继续下一步
						if item.FkJoinUsersId == userId {
							curUserIsJoinUser = true
							// 已经审批过(首次提交失败后的重复提交场景)不再重复更新状态、重复记录历史
							if item.Status == 0 {
								// 更新当前步骤参与审批人表状态为已审批
								_ = w.updateCurStepJoinUserStatus(item.WfApproveStepCurrentJoinUsersId, 1)
								// 记录步骤到历史表, 当 noApproveUserCounts = 1 说明是最后一个审批人，历史记录在后端的代码统一记录
								if noApproveUserCounts > 1 {
									_ = w.insertApproveStepHistory(tmpApproveActionParams, int(userId), int(item.WfApproveStepCurrentJoinUsersId))
								}
							}
						}
					}
					// 当前提交用户不是参与当前步骤的审批人(例如：admin等，不允许继续操作)
					if !curUserIsJoinUser {
						return errors.New("您不在当前节点审批人列表中，不允许执行审批操作")
					}
					// 执行后台sql表达式 - 串申、并审每次操作都要执行sql表达式
					if err = w.execSqlExpr(tmpApproveActionParams, false); err != nil {
						return err
					}
					// 最后检查是否所有审批人都已审批
					// 如果没有就返回nil 等带其他人继续审批
					if !w.checkAllJoinUserApproved(tmpApproveActionParams.ApproveAction.WfApproveStepCurrentId) {
						// 4. 如果存在，同时当前人已经是最后一个审批人，那么更新参与人表状态 - 程序继续下一步
						return nil
					}
				}
			}

			// 1.将最终审批用户记录在当前步骤审批表
			finalJoinApproveUserIds := w.getNextNodeApproveUserIds(tmpApproveActionParams)
			if finalJoinApproveUserIds == "" {
				return errors.New("下(前)一个节点: " + tmpApproveActionParams.NextNodeApproveParams.WfNodeTitle + " 的审批人不能为空,请联系管理员设置")
			}
			// 2.执行后台sql表达式
			if err = w.execSqlExpr(tmpApproveActionParams, false); err != nil {
				return err
			}
			if err, currentLastId = w.insertCurrentApproveStep(tmpApproveActionParams, finalJoinApproveUserIds); err != nil {
				return err
			}
			// 下一个节点参与审批人记录在当前步骤审批表中
			if err = w.insertCurrentApproveUser(currentLastId, finalJoinApproveUserIds); err != nil {
				return err
			}

			// 4.记录审批流程节点、连线的操作状态参数
			if err = w.insertNodeLineStatusParams(tmpApproveActionParams); err != nil {
				return err
			}
			// 5.将正在执行的当前步骤审批信息状态更新为失效（0=已审批 1=进行中）
			if err = w.updateCurrentApproveStepStatus(tmpApproveActionParams.ApproveAction.WfApproveStepCurrentId, 0, int(userId)); err != nil {
				return err
			}

			if err = w.insertApproveStepHistory(tmpApproveActionParams, int(userId), int(currentLastId)); err != nil {
				return err
			}

			// 如果是最后一个审批人（noApproveUserCounts = 1） - 那么执行当前节点的离开事件(sql)
			// if (tmpApproveActionParams.ApproveAction.ApproveMethod == 3 || tmpApproveActionParams.ApproveAction.ApproveMethod == 4) &&
			// 	noApproveUserCounts == 1 {
			// 	if err = w.execSqlExpr(tmpApproveActionParams, true); err != nil {
			// 		return err
			// 	}
			// } else if tmpApproveActionParams.ApproveAction.ApproveMethod == 1 || tmpApproveActionParams.ApproveAction.ApproveMethod == 2 {
			// 	// 单人单审、 或者多人单审，这种一次性审批，本身就是最后一个审批人
			// 	if err = w.execSqlExpr(tmpApproveActionParams, true); err != nil {
			// 		return err
			// 	}
			// }
			// 如果是最后一个审批人（noApproveUserCounts = 1） - 那么执行当前节点的离开事件(sql)
			if noApproveUserCounts == 1 {
				if err = w.execSqlExpr(tmpApproveActionParams, true); err != nil {
					return err
				}
			}

		default:

		}
		if err == nil {
			w.handlerWfActionRelaBusinessLogic(tmpApproveActionParams)
		}
	}
	return nil
}

// 获取当前步骤参与审批的人员与审批结果信息(返回当前步骤全部参与人，包含已审批、待审批)
// @counts 表示其中待审批(status=0)的人员数量
func (w *WfApproveActionModel) getCurStepJoinUserInfo(wfApprovestepCurrentId int) (list []WfApproveCurrentStepJoinUser, counts int) {
	sql := `
	select   a.id,a.fid,
	b.id  as   wf_approve_step_current_join_users_id,  b.fk_join_users_id, b.wf_priority, b.status
	from     tb_wf_approve_step_current  a  ,  tb_wf_approve_step_current_join_users  b
	where
	a.id=b.fk_wf_approve_step_current_id
	and a.id=?
	order   by  b.wf_priority  desc
	`
	_ = w.Raw(sql, wfApprovestepCurrentId).Find(&list)
	for _, item := range list {
		if item.Status == 0 {
			counts++
		}
	}
	return list, counts
}

// 更新当前步骤参与审批人表状态
func (w *WfApproveActionModel) updateCurStepJoinUserStatus(wfApproveStepCurrentJoinUsersId int64, status int64) (err error) {
	sql := `
	update  tb_wf_approve_step_current_join_users  set  status=?  where  id=?
	`
	err = w.Exec(sql, status, wfApproveStepCurrentJoinUsersId).Error
	return
}

// 更新当前步骤参与审批人表状态2
func (w *WfApproveActionModel) updateCurStepJoinUserStatus2(wfCurrentStepId int, wfApproveStepCurrentJoinUsersId int64, status int64) (err error) {
	sql := `
	update  tb_wf_approve_step_current_join_users  set  status=?  where  fk_wf_approve_step_current_id=?  and  fk_join_users_id=?
	`
	err = w.Exec(sql, status, wfCurrentStepId, wfApproveStepCurrentJoinUsersId).Error
	return
}

// 检查当前步骤是否所有审批人都已审批
func (w *WfApproveActionModel) checkAllJoinUserApproved(wfApprovestepcurrentId int) bool {
	sql := `
	select  count(*)  as  counts  from  tb_wf_approve_step_current_join_users  where  fk_wf_approve_step_current_id=?  and  status=0
	`
	var counts int64
	_ = w.Raw(sql, wfApprovestepcurrentId).First(&counts)
	return counts == 0
}

// 通过岗位id获取岗位下的所有用户
func (w *WfApproveActionModel) getUsersByPostIds(postIds string) (userList []NodeJoinUsers) {
	sql := `
	SELECT DISTINCT a.id,a.user_name,a.real_name FROM  tb_users a  LEFT JOIN  tb_auth_post_members b ON a.id=b.fr_user_id
	WHERE  FIND_IN_SET(b.fr_auth_organization_post_id,?)
	`
	w.Raw(sql, postIds).Find(&userList)
	return
}

// 通过sql表达式获取用户
func (w *WfApproveActionModel) getUsersBySqlExpr(sqlExpr string) (userList []NodeJoinUsers) {
	// 必须是 select 开头
	if strings.HasPrefix(sqlExpr, "SELECT") || strings.HasPrefix(sqlExpr, "select") {
		w.Raw(sqlExpr).Find(&userList)
	} else if sqlExpr != "" {
		variable.ZapLog.Warn("查找审批人的sql必须以 select 开头，请及时修正 SQL：" + sqlExpr)
	}
	return
}

// 根据审批节点信息 - 查找历史审批人
func (w *WfApproveActionModel) getUsersByHisStep(ApproveActionParams data_type.ApproveActionParams) (hisApproveUserId string) {
	sql := `
	SELECT  CONCAT(fk_approve_user_id,'')  AS his_approve_user_id   
	FROM  tb_wf_approve_step_history  
	 WHERE   wf_approve_no=?  AND   wf_node_type=?  AND   wf_node_id=?
	`
	w.Raw(sql, ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.NextNodeApproveParams.WfNodeType, ApproveActionParams.NextNodeApproveParams.WfNodeId).First(&hisApproveUserId)
	return
}

// 查找下一个节点的审批人ids
func (w *WfApproveActionModel) getNextNodeApproveUserIds(ApproveActionParams data_type.ApproveActionParams) (finalJoinApproveUserIds string) {
	// 首先判断是否为开始节点,如果是退回操作，那么开始节点的审批人就是发起人
	if ApproveActionParams.ApproveAction.WfAction == "wfBack" {
		if ApproveActionParams.NextNodeApproveParams.WfNodeType == "custom-start" {
			return w.getUsersByHisStep(ApproveActionParams)
		}
	}
	var nextNodeJoinUserList []NodeJoinUsers
	// 首先处理下一个节点参与人 - 必须保证下一个节点参与人不能为空
	if len(ApproveActionParams.NextNodeApproveParams.ApproveSetUserList) > 0 {
		for _, item := range ApproveActionParams.NextNodeApproveParams.ApproveSetUserList {
			if item.UserName == "wf-commit-username" && item.Id == 0 {
				nextNodeJoinUserList = append(nextNodeJoinUserList, NodeJoinUsers{
					Id:       ApproveActionParams.ApproveAction.WfCommitUserId,
					UserName: "wf-commit-username",
					RealName: "流程发起人(自动解析)",
				})
			} else {
				nextNodeJoinUserList = append(nextNodeJoinUserList, NodeJoinUsers{
					Id:       item.Id,
					UserName: item.UserName,
					RealName: item.RealName,
				})
			}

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
	// 最后删除配置项中的排除用户
	if len(ApproveActionParams.NextNodeApproveParams.ExcludeUsers) == 0 {
		// 如果排除用户列表为空，直接添加所有用户
		for _, item := range nextNodeJoinUserList {
			finalJoinApproveUserIds += strconv.Itoa(item.Id) + ","
		}
	} else {
		// 如果排除用户列表不为空，进行排除逻辑
		for _, item := range nextNodeJoinUserList {
			shouldExclude := false
			for _, excludeUser := range ApproveActionParams.NextNodeApproveParams.ExcludeUsers {
				if excludeUser.Id == item.Id {
					shouldExclude = true
					break
				}
			}
			if !shouldExclude {
				finalJoinApproveUserIds += strconv.Itoa(item.Id) + ","
			}
		}
	}
	finalJoinApproveUserIds = strings.TrimRight(finalJoinApproveUserIds, ",")
	finalJoinApproveUserIds = strings.TrimLeft(finalJoinApproveUserIds, ",")
	return w.sortAndDeduplicateUserIds(finalJoinApproveUserIds)
}

// 将审批节点参与人的userid进行排序 + 去重
func (w *WfApproveActionModel) sortAndDeduplicateUserIds(finalJoinApproveUserIds string) (joinApproveUserIds string) {
	sql := `SELECT IFNULL(GROUP_CONCAT(id  ORDER BY  wf_priority  DESC  SEPARATOR ','),'')  AS  join_users_ids FROM tb_users  where   find_in_set(id,?)`
	_ = w.Raw(sql, finalJoinApproveUserIds).First(&joinApproveUserIds)
	return
}

// 执行后台sql表达式
// @ApproveActionParams  请求参数
// @isOnlyExecNodeLeaveEvent 是否只执行node节点的离开事件sql表达式，真 =执行，假 =不执行(只执行type!=wfLeave 的sql表达式)
// 备注： 离开事件是在前面的全部逻辑执行完毕，最后调用的，因此sql也是在最后被执行的
func (w *WfApproveActionModel) execSqlExpr(ApproveActionParams data_type.ApproveActionParams, isOnlyExecNodeLeaveEvent bool) (err error) {
	for _, item := range ApproveActionParams.SqlExpr {

		if isOnlyExecNodeLeaveEvent {
			//  只执行node的离开事件的sql表达式
			if item.Type == "wfLeave" {
				sqlSplit := strings.Split(item.SqlCodeReplaced, ";")
				for _, sql := range sqlSplit {
					if len(sql) > 5 {
						//fmt.Println("调试 wfLeave-event-sql：", sql)
						if err = w.Exec(sql).Error; err != nil {
							return errors.New("后台执行sql表达式出错(event-type=wfLeave)，请联系管理员排查日志")
						}
					}
				}
			}
		} else {
			//  不执行node的离开事件的sql表达式
			if item.Type != "wfLeave" {
				sqlSplit := strings.Split(item.SqlCodeReplaced, ";")
				for _, sql := range sqlSplit {
					if len(sql) > 5 {
						if err = w.Exec(sql).Error; err != nil {
							return errors.New("后台执行sql表达式出错(event-type!=wfLeave)，请联系管理员排查日志")
						}
					}
				}
			}
		}

	}
	return nil
}

// 将下一个审批节点信息记录到 - 当前步骤记录
func (w *WfApproveActionModel) insertCurrentApproveStep(ApproveActionParams data_type.ApproveActionParams, finalJoinApproveUserIds string) (err error, lastId int) {
	// 开始处理下一个节点做为当前审批步骤信息的数据
	var tmpApproveSetUserList = ""
	// 处理下一个节点参与人(即当前步骤的审批人) - 必须保证下一个节点参与人不能为空
	for _, item := range ApproveActionParams.NextNodeApproveParams.ApproveSetUserList {
		tmpApproveSetUserList += strconv.Itoa(item.Id) + ","
	}
	tmpApproveSetUserList = strings.TrimRight(tmpApproveSetUserList, ",")

	var tmpApproveSetPostList = ""
	// 处理下一个节点参与人(即当前步骤的审批人) - 必须保证下一个节点参与人不能为空
	for _, item := range ApproveActionParams.NextNodeApproveParams.ApproveSetPostList {
		tmpApproveSetPostList += strconv.Itoa(item.Id) + ","
	}
	tmpApproveSetPostList = strings.TrimRight(tmpApproveSetPostList, ",")

	var tmpExcludeUsers = ""
	// 处理下一个节点参与人(即当前步骤的审批人) - 必须保证下一个节点参与人不能为空
	for _, item := range ApproveActionParams.NextNodeApproveParams.ExcludeUsers {
		tmpExcludeUsers += strconv.Itoa(item.Id) + ","
	}
	tmpExcludeUsers = strings.TrimRight(tmpExcludeUsers, ",")
	// 下一步信息就是未来的当前步骤信息
	sql := `
		INSERT INTO tb_wf_approve_step_current (fid,wf_approve_no,wf_version,form_id_uuid,wf_node_type,wf_cur_node_id,wf_cur_node_title,fk_wf_design_info_id,approve_method,approve_set_user_list,approve_set_post_list,
												approve_find_user_by_sql_expr,approve_find_user_by_sql_expr_replaced,exclude_users,approve_final_users,status,wf_title,wf_sub_title)
		SELECT  ?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?   FROM   DUAL   WHERE  NOT  EXISTS (
		    SELECT 1  FROM   tb_wf_approve_step_current a WHERE  a.wf_approve_no=?  AND   a.wf_cur_node_id=?  AND  a.status=1
		)
		`
	tmpStatus := 1
	if ApproveActionParams.NextNodeApproveParams.WfNodeType == "custom-merge" {
		tmpStatus = 0
	}
	err = w.Exec(sql, ApproveActionParams.ApproveAction.WfApproveStepCurrentId,
		ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.ApproveAction.WfVersion,
		ApproveActionParams.ApproveAction.FormIdUuid,
		ApproveActionParams.NextNodeApproveParams.WfNodeType, ApproveActionParams.NextNodeApproveParams.WfNodeId,
		ApproveActionParams.NextNodeApproveParams.WfNodeTitle, ApproveActionParams.NextNodeApproveParams.FkWfDesignInfoId,
		ApproveActionParams.NextNodeApproveParams.ApproveMethod,
		tmpApproveSetUserList, tmpApproveSetPostList,
		ApproveActionParams.NextNodeApproveParams.ApproveFindUserBySqlExpr,
		ApproveActionParams.NextNodeApproveParams.ApproveFindUserBySqlExprReplaced,
		tmpExcludeUsers, finalJoinApproveUserIds, tmpStatus, ApproveActionParams.ApproveAction.WfApproveTitle,
		ApproveActionParams.ApproveAction.WfCommitUserInfo, // 流程提交用户信息作为副标题 - 方便后续管理、搜索
		ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.NextNodeApproveParams.WfNodeId).Error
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
func (w *WfApproveActionModel) insertCurrentApproveUser(currentApproveStepId int, finalNodeJoinUserIds string) (err error) {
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
// @ApproveActionParams 审批操作参数
// @currentApproveUser  当前审批人
// @wfApproveStepCurrentId 当前审批步骤表的Id，适用于最后一步，程序会在当前表插入结束节点记录，返回最新当前步骤id，该ID只能从当前步骤表返回，页面提交的参数没有该ID
func (w *WfApproveActionModel) insertApproveStepHistory(ApproveActionParams data_type.ApproveActionParams, currentApproveUser, wfApproveStepCurrentId int) (err error) {
	if ApproveActionParams.ApproveAction.WfApproveStepCurrentId > 0 {
		if ApproveActionParams.ApproveAction.AdditionUserIds != "" {
			ApproveActionParams.ApproveAction.WfAction = "wfNextAfter"
		}
		sql := `
	INSERT INTO tb_wf_approve_step_history (fk_wf_approve_step_current_id,wf_approve_no,wf_node_type,wf_node_id,wf_cur_node_title,is_view,fk_approve_user_id,approve_method,approve_action,approve_ideas,start_datetime,mention_user_ids)
	SELECT   a.id,a.wf_approve_no,a.wf_node_type,a.wf_cur_node_id,a.wf_cur_node_title,1,?,a.approve_method,?,?,a.created_at,?
	FROM   tb_wf_approve_step_current  a   
	WHERE  a.id=? 
	ORDER  BY  a.id  ASC
	`
		err = w.Exec(sql, currentApproveUser,
			ApproveActionParams.ApproveAction.WfAction, ApproveActionParams.ApproveAction.ApproveIdeas, ApproveActionParams.ApproveAction.MentionUserIds,
			ApproveActionParams.ApproveAction.WfApproveStepCurrentId).Error
		if err != nil {
			return errors.New("保存历史步骤信息出错，请联系管理员排查日志")
		} else if ApproveActionParams.ApproveAction.ApproveMethod == 3 {
			// 并审时，一个人存在多次审批操作 - 审批意见需要更新
			sql = `
			update  tb_wf_approve_step_history  
			set  approve_ideas=?,mention_user_ids=?  
			where  fk_wf_approve_step_current_id=?  AND  wf_approve_no=?  AND wf_node_id=?  AND  fk_approve_user_id=?
			`
			_ = w.Exec(sql, ApproveActionParams.ApproveAction.ApproveIdeas, ApproveActionParams.ApproveAction.MentionUserIds,
				ApproveActionParams.ApproveAction.WfApproveStepCurrentId,
				ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.ApproveAction.WfNodeId, currentApproveUser)
		}

		// 历史表查询信息以后 - 更新审批人的基本信息 - 方便在历史步骤中显示关键信息
		var lastId = 0
		sql = "select  last_insert_id() as lastId"
		err = w.Raw(sql).First(&lastId).Error
		if err != nil {
			return errors.New("写入历史步骤信息——>执行 select  last_insert_id() 出错，请联系管理员排查日志")
		}
		sql = `
			update  tb_wf_approve_step_history  a   left   join   tb_users  b  
			on a.fk_approve_user_id=b.id
			set   approve_user_info=concat(b.HR_DEPT_NAME,' / ',b.HR_SUB_DEPT_NAME)
			where 
			a.id=?
		`
		err = w.Exec(sql, lastId).Error
		if err != nil {
			return errors.New("写入历史步骤信息后，更新审批人基本信息出错，请联系管理员排查日志")
		}

		// 如果下一步是结束节点 - 那么同时将下一步的审批人也记录到历史表中
		if ApproveActionParams.NextNodeApproveParams.WfNodeType == "custom-stop" {
			// 多人并审、串申 - 如果所有参与人没有审批完成，就不能将结束节点也记录到历史表中
			if (ApproveActionParams.ApproveAction.ApproveMethod == 3 || ApproveActionParams.ApproveAction.ApproveMethod == 4) &&
				w.checkAllJoinUserApproved(ApproveActionParams.ApproveAction.WfApproveStepCurrentId) == false {
				return nil
			}
			sql = `
		INSERT INTO tb_wf_approve_step_history (fk_wf_approve_step_current_id,wf_approve_no,wf_node_type,wf_node_id,wf_cur_node_title,is_view,fk_approve_user_id,approve_method,approve_action,approve_ideas)
		select ?, a.wf_approve_no,a.wf_node_type,a.wf_cur_node_id,a.wf_cur_node_title,1,substring_index(a.approve_final_users,',',1),1,'wfFinish','审批结束' 
		from   tb_wf_approve_step_current  a 
		where  a.id=?
		`
			err = w.Exec(sql, wfApproveStepCurrentId, wfApproveStepCurrentId).Error
			if err != nil {
				return errors.New("保存历史步骤信息出错，请联系管理员排查日志")
			}
			// 流程结束时 - 同时更新流程编号关联的流程模板状态为已完成
			sql = `
			update  tb_wf_approve_step_current_rela_full_graph  set  status=1,updated_at=NOW()  where   wf_approve_no=?  and  wf_version=?
			`
			_ = w.Exec(sql, ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.ApproveAction.WfVersion)
		}
	}

	return nil
}

// 记录当前最新的流程图数据
func (w *WfApproveActionModel) insertCurrentWfGraphData(ApproveActionParams data_type.ApproveActionParams) (err error) {
	sql := `
			select  id  from  tb_wf_approve_step_current_rela_full_graph  where  wf_approve_no=?  AND  wf_version=?
		`
	var lastId int64
	err = w.Raw(sql, ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.ApproveAction.WfVersion).First(&lastId).Error
	if err != nil {
		return errors.New("查询当前最新的流程图数据出错，请联系管理员排查日志")
	} else {
		if lastId == 0 {
			sql = `
				INSERT INTO tb_wf_approve_step_current_rela_full_graph (wf_approve_no,wf_graph,wf_node_set,wf_no,wf_name,wf_version,page_code)
				SELECT ?,?,?,?,?,?,?  from  dual where  not exists(
				    select 1 from  tb_wf_approve_step_current_rela_full_graph b where  b.wf_approve_no=?  AND  b.wf_version=?
				)
				`
			err = w.Exec(sql, ApproveActionParams.ApproveAction.WfApproveNo,
				ApproveActionParams.CurrentWfGraphData.WfGraph, ApproveActionParams.CurrentWfGraphData.WfNodeSet,
				ApproveActionParams.ApproveAction.WfNo, ApproveActionParams.ApproveAction.WfName, ApproveActionParams.ApproveAction.WfVersion,
				ApproveActionParams.ApproveAction.PageCode, ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.ApproveAction.WfVersion).Error
			if err != nil {
				return errors.New("保存当前最新的流程图数据出错，请联系管理员排查日志")
			}
		}
	}

	return nil
}

// 记录审批流程节点、连线的操作参数
func (w *WfApproveActionModel) insertNodeLineStatusParams(ApproveActionParams data_type.ApproveActionParams) (err error) {
	sqlInsert := `
	INSERT INTO tb_wf_approve_node_line_status_params (approve_no,node_type,ele_id,status)
	SELECT  ? , ? , ? , ?  FROM   DUAL    WHERE not  exists(
		SELECT 1  FROM tb_wf_approve_node_line_status_params b WHERE  b.approve_no=?  AND  b.node_type=?  AND  b.ele_id=?
	      )
	`
	sqlInsertUpdate := `
			UPDATE tb_wf_approve_node_line_status_params  
			SET status=?  
			WHERE approve_no=?  and  node_type=?  and  ele_id=?
			`
	for _, item := range ApproveActionParams.NodeLineChangeParams {
		// 数据插入操作
		err = w.Exec(sqlInsert, ApproveActionParams.ApproveAction.WfApproveNo, item.NodeType, item.EleId, item.Status,
			ApproveActionParams.ApproveAction.WfApproveNo, item.NodeType, item.EleId).Error
		if err != nil {
			return errors.New("保存审批流程节点、连线的操作状态参数出错，请联系管理员排查日志")
		} else {
			// 更新操作
			sqlInsertUpdate = `
			UPDATE tb_wf_approve_node_line_status_params  
			SET status=?  
			WHERE approve_no=?  and  node_type=?  and  ele_id=?
			`
			err = w.Exec(sqlInsertUpdate, item.Status,
				ApproveActionParams.ApproveAction.WfApproveNo, item.NodeType, item.EleId).Error
			if err != nil {
				return errors.New("更新审批流程节点、连线的操作状态参数出错，请联系管理员排查日志")
			}
		}
	}
	return nil
}

// 删除指定流程编号的所有数据
func (w *WfApproveActionModel) DelWfByApproveNo(wfApproveNo string) (err error) {
	// 1、删除当前步骤关联的用户数据
	sql := `
		delete from   tb_wf_approve_step_current_join_users   where   fk_wf_approve_step_current_id  in(
			SELECT b.id  from   tb_wf_approve_step_current  b  where   b.wf_approve_no=? 
			)
		`
	err = w.Exec(sql, wfApproveNo).Error
	if err != nil {
		return errors.New(DelWfByApproveNoErr)
	}
	// 2、删除当前步骤信息
	sql = `
		delete from   tb_wf_approve_step_current   where   wf_approve_no=? 
		`
	err = w.Exec(sql, wfApproveNo).Error
	if err != nil {
		return errors.New(DelWfByApproveNoErr)
	}
	// 3、删除历史步骤信息
	sql = `
		delete from   tb_wf_approve_step_history    where   wf_approve_no=? 
		`
	err = w.Exec(sql, wfApproveNo).Error
	if err != nil {
		return errors.New(DelWfByApproveNoErr)
	}
	// 4、删除流程编号起草时绑定的流程图数据
	sql = `
		delete from   tb_wf_approve_step_current_rela_full_graph    where   wf_approve_no=? 
		`
	err = w.Exec(sql, wfApproveNo).Error
	if err != nil {
		return errors.New(DelWfByApproveNoErr)
	}
	// 5、删除流程审批时记录的节点、连线的操作状态参数
	sql = `
		delete from   tb_wf_approve_node_line_status_params   where   approve_no=? 
		`
	err = w.Exec(sql, wfApproveNo).Error
	if err != nil {
		return errors.New(DelWfByApproveNoErr)
	}
	return nil
}
