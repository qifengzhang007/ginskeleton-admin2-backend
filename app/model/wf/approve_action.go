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
func (w *WfApproveActionModel) GetCurApproveStep(approveNo, formPageCode string) (wfCurApproveStep WfCurApproveStepInfo) {
	var item WfStepItem
	sql := ""
	if approveNo == "" {
		// 首先获取当前步骤信息
		sql = `
		SELECT  a.*,b.real_name  AS   fk_add_user_name,? as  wf_approve_no
		FROM   tb_wf_design_info a  LEFT  JOIN  tb_users  b ON  a.fk_add_user_id=b.id
		WHERE    a.page_code=?  AND  a.status=1 
		AND  a.fk_add_user_id=b.id 
		ORDER   BY a.wf_version  DESC, a.updated_at  DESC  LIMIT  1
		`
		w.Raw(sql, approveNo, formPageCode).First(&item)
		item.WfNodeType = "custom-start"
		item.WfCurNodeTitle = "开始"
		item.WfCurNodeId = ""
		item.ApproveMethod = 1
		wfCurApproveStep.ApproveActionParams = []ApproveActionParams{}
	} else {
		// 首先获取当前步骤信息
		sql = `
		SELECT  
		a.id as  wf_approve_step_current_id,a.wf_node_type,a.wf_cur_node_id,a.wf_cur_node_title,a.approve_ideas,
		a.approve_method,(case  a.approve_method  when 1 then  '单人单审'  when 2 then '多人单审'  when 3 then  '多人并审'  when  4  then  '多人串审'  else '未知' end) as approve_method_name,
		b.*,a.approve_final_users ,c.id as  fk_add_user_id,c.real_name  AS   fk_add_user_name
		FROM   tb_wf_approve_step_current  a , tb_wf_approve_step_current_rela_full_graph b  , tb_users  c , tb_wf_approve_step_current_join_users d
		WHERE 
		a.status=1
		AND a.id=d.fk_wf_approve_step_current_id
        AND d.fk_join_users_id=c.id AND  d.status=0
		AND a.wf_approve_no=b.wf_approve_no  
		AND a.wf_approve_no=?
		ORDER BY a.id  DESC 
		LIMIT  1
		`
		w.Raw(sql, approveNo).First(&item)
		// 补充当前审批节点的审批人
		item.FkAddUserName = w.getApproveUserRealNameByCurStepId(int64(item.ApproveMethod), item.WfApproveStepCurrentId)
		// 查询审批动作操作参数
		sql = `
		SELECT  approve_no,	node_type,ele_id,status  FROM  tb_wf_approve_node_line_status_params  WHERE  approve_no=?
		`
		w.Raw(sql, approveNo).Find(&wfCurApproveStep.ApproveActionParams)
		// 查询历史审批步骤明细
		sql = `
		SELECT a.wf_node_type,a.wf_cur_node_title AS  node_title,a.wf_node_id,a.fk_approve_user_id,b.real_name,
		       (case  a.approve_method  when 1 then  '单人单审'  when 2 then '多人单审'  when 3 then  '多人并审'  when  4  then  '多人串审'  else '未知' end) as approve_method_name,
		       a.approve_ideas,a.approve_action,
		       (case  a.approve_action  when 'wfNext' then  '提交'  when 'wfBack' then '退回'  when 'wfSave' then  '保存'   
		           when 'wfFinish'     then  '审批结束'    when 'wfBackToStart' then  '退回发起人' 
		           when 'wfBeforeNext' then  '加签(前置)'  when 'wfNextAfter'   then  '加签(后置)'  else '未知' end) AS   approve_action_name,
		    a.start_datetime,a.created_at
		FROM  tb_wf_approve_step_history a ,  tb_users  b  
		WHERE   
		a.fk_approve_user_id=b.id
		AND a.wf_approve_no=? 
		ORDER  BY  a.id   ASC 
		`
		w.Raw(sql, approveNo).Find(&wfCurApproveStep.HistoryApproveStepDetail)
	}
	// 给历史步骤添加当前审批节点信息
	if item.WfNodeType != "custom-stop" {
		wfCurApproveStep.HistoryApproveStepDetail = append(wfCurApproveStep.HistoryApproveStepDetail, historyApproveStep{
			WfNodeType:        item.WfNodeType,
			NodeTitle:         item.WfCurNodeTitle,
			WfNodeId:          item.WfCurNodeId,
			FkApproveUserId:   item.FkAddUserId,
			RealName:          item.FkAddUserName,
			ApproveIdeas:      item.ApproveIdeas,
			ApproveMethodName: item.ApproveMethodName,
			ApproveAction:     "-", //  当前步骤的标记
			ApproveActionName: "",
			StartDatetime:     "-",
			CreatedAt:         "-",
		})
	}

	wfCurApproveStep.WfStepItem = item
	return
}

// 根据当前审批节点id查询审批人
// @wfApproveStepCurrentId  表示当前审批表的id，int 类型
func (w *WfApproveActionModel) getApproveUserRealNameByCurStepId(ApproveMethod, wfApproveStepCurrentId int64) (realNames string) {
	if wfApproveStepCurrentId == 0 {
		return ""
	}
	sql := `
	SELECT   
	    (case ?  when 4  then  ifnull(GROUP_CONCAT(b.real_name  ORDER  BY a.wf_priority  DESC SEPARATOR ' —> '),'') 
	     else  ifnull(GROUP_CONCAT(b.real_name  ORDER  BY a.wf_priority  DESC SEPARATOR '、 '),'')   end )   AS real_names
	FROM   tb_wf_approve_step_current_join_users  a , tb_users  b  
	WHERE
	a.status=0
	AND a.fk_join_users_id=b.id
	AND  a.fk_wf_approve_step_current_id=?
	`
	w.Raw(sql, ApproveMethod, wfApproveStepCurrentId).First(&realNames)
	return

}

func (w *WfApproveActionModel) WfSaveCurrentStep(approveNo, wfCurNodeId, approveIdeas string) (err error) {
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

// 退回到开始节点
func (w *WfApproveActionModel) WfBackToStart(currentApproveStepId, approveUserId int, approveNo, approveIdeas, mentionUserIds string) (err error) {

	var startNodeId int64 //查询流程编号对应开始节点相关的表id
	sql := `
	SELECT   id  FROM  tb_wf_approve_step_current  a  WHERE   a.wf_approve_no=?  AND   fid=0  
	`
	w.Raw(sql, approveNo).First(&startNodeId)
	if startNodeId <= 0 {
		return errors.New("查询开始节点失败 - 请联系管理员排查日志")
	}
	// 开始节点更新状态为 激活
	sql = `
	UPDATE  tb_wf_approve_step_current a SET   a.STATUS=1 ,mention_user_ids=? WHERE  a.id=?  AND   a.fid=0
	`
	if err = w.Exec(sql, mentionUserIds, startNodeId).Error; err != nil {
		return errors.New(approveNo + " - 更新开始节点状态为激活出错")
	}
	// 非开始节点更新状态为 失效
	sql = `
	UPDATE  tb_wf_approve_step_current  SET   STATUS=0  WHERE  wf_approve_no=? AND   fid!=0 
	`
	if err = w.Exec(sql, approveNo).Error; err != nil {
		return errors.New(approveNo + " - 更新非开始节点状态为失效出错")
	}
	// 将开始节点的审批人(发起人)插入审批表
	sql = `
	INSERT   INTO  tb_wf_approve_step_current_join_users(fk_wf_approve_step_current_id,fk_join_users_id,wf_priority,STATUS)
	SELECT  a.id,a.approve_final_users, 1,0  FROM  tb_wf_approve_step_current  a  WHERE   a.id=?  AND  NOT  EXISTS(
	SELECT 1  FROM  tb_wf_approve_step_current_join_users  b WHERE  b.fk_wf_approve_step_current_id=a.id AND  b.fk_join_users_id=a.approve_final_users
	)
	`
	if err = w.Exec(sql, startNodeId).Error; err != nil {
		return errors.New(approveNo + " - 流程退回发起人，开始节点审批人写入出错")
	}

	// 修改前端节点状态  开始节点为 passing
	sql = `
	UPDATE  tb_wf_approve_node_line_status_params  SET  STATUS='passing'   WHERE    approve_no=?  AND  node_type='custom-start'
	`
	if err = w.Exec(sql, approveNo).Error; err != nil {
		return errors.New(approveNo + " - 流程退回发起人，前端节点状态修改出错")
	}
	// 修改前端节点状态 - 非开始节点为 back
	sql = `
	UPDATE  tb_wf_approve_node_line_status_params  SET  STATUS='back'   WHERE    approve_no=?  AND  node_type!='custom-start'
	`
	if err = w.Exec(sql, approveNo).Error; err != nil {
		return errors.New(approveNo + " - 流程退回发起人，前端节点状态修改出错")
	}

	// 最后历史记录表写入记录
	sql = `
	INSERT  INTO  tb_wf_approve_step_history(fk_wf_approve_step_current_id,wf_approve_no,wf_node_type,wf_node_id,approve_method,wf_cur_node_title,
	is_view,fk_approve_user_id,approve_action,approve_ideas,start_datetime)
	SELECT  a.id,a.wf_approve_no,a.wf_node_type, a.wf_cur_node_id,a.approve_method, a.wf_cur_node_title,1,?, 'wfBackToStart',?,a.created_at
	FROM  tb_wf_approve_step_current  a  WHERE   a.id=?
	`
	if err = w.Exec(sql, approveUserId, approveIdeas, currentApproveStepId).Error; err != nil {
		return errors.New(approveNo + " - 流程退回发起人，历史记录写入出错")
	}

	return nil
}

// 撤回流程
func (w *WfApproveActionModel) WfRecall(currentApproveStepId int, approveNo string) (err error) {

	sql := `
	select   fid  from  tb_wf_approve_step_current  where   id=?   and  status=1  and   wf_node_type  not  in ('custom-stop','custom-start')
	`
	var fid int64 // 表示前一步的审批步骤id
	w.Raw(sql, currentApproveStepId).First(&fid)
	if fid <= 0 {
		return errors.New("当前审批步骤不满足撤回条件 - 无法撤回")
	}

	//删除当前步骤
	sql = `
	DELETE FROM  tb_wf_approve_step_current  WHERE  id=?
	`
	if err = w.Exec(sql, currentApproveStepId).Error; err != nil {
		return errors.New("撤回操作失败-请联系管理员排查日志")
	}
	//删除当前步骤审批人
	sql = `
	DELETE FROM  tb_wf_approve_step_current_join_users  WHERE  fk_wf_approve_step_current_id=?
	`
	if err = w.Exec(sql, currentApproveStepId).Error; err != nil {
		return errors.New("撤回操作失败-请联系管理员排查日志")
	}
	//删除历史步骤
	sql = `
	DELETE FROM  tb_wf_approve_step_history  WHERE  fk_wf_approve_step_current_id=?  and  wf_approve_no=?
	`
	if err = w.Exec(sql, fid, approveNo).Error; err != nil {
		return errors.New("撤回操作失败-请联系管理员排查日志")
	}

	//修改上一步为当前步骤
	sql = `
	UPDATE  tb_wf_approve_step_current  SET  status=1,updated_at=NOW()  WHERE  id=?
	`
	if err = w.Exec(sql, fid).Error; err != nil {
		return errors.New("撤回操作失败-请联系管理员排查日志")
	}
	// 节点状态记录表数据保持与撤回状态一致
	var preStepNodeId string // 前一步节点的id
	sql = "select   wf_cur_node_id  from  tb_wf_approve_step_current  where   id=? "
	w.Raw(sql, fid).First(&preStepNodeId)

	// 删除当前记录表对应的的状态
	var tmpId int64 // 节点对应的最新一条Id
	sql = " SELECT id FROM tb_wf_approve_node_line_status_params WHERE ele_id=?  and  approve_no=?  order  by  id  desc  LIMIT 1"
	w.Debug().Raw(sql, preStepNodeId, approveNo).First(&tmpId)
	sql = `
	delete from tb_wf_approve_node_line_status_params   WHERE id >?  and  approve_no=? 
	`
	if err = w.Debug().Exec(sql, tmpId, approveNo).Error; err != nil {
		return errors.New("撤回操作失败-请联系管理员排查日志")
	}
	sql = `
	update tb_wf_approve_node_line_status_params set status='passing' WHERE id=?
	`
	if err = w.Debug().Exec(sql, tmpId).Error; err != nil {
		return errors.New("撤回操作失败-请联系管理员排查日志")
	}
	return nil
}

// 2.审批流程(提交、退回、保存等操作)
// @userId  表示当前登录用户的id，即 操作人的 userid
func (w *WfApproveActionModel) WfAction(ctx *gin.Context, userId int64) (err error) {
	tmpApproveActionParams, isOk := ctx.MustGet(variable.SystemWfActionParamsKey).(data_type.ApproveActionParams)
	if isOk {
		var wfApproveNo string // 工作流编号，发起人首次提交的流程没有编号，需要后台生成
		if tmpApproveActionParams.ApproveAction.WfApproveNo == "" {
			wfApproveNo = CreateWfNoRecordModel("").GetWfNo(tmpApproveActionParams.ApproveAction.PageCode)
			tmpApproveActionParams.ApproveAction.WfApproveNo = wfApproveNo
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
			// 处理多人并审、多人串申的复杂场景
			// ApproveMethod 审批方式：
			// 1-单人单审，2-多人单审  单审场景不需要特殊处理
			// 3-多人并审，4-多人串审  // 需要特殊处理

			if tmpApproveActionParams.ApproveAction.WfAction == "wfNext" &&
				(tmpApproveActionParams.ApproveAction.ApproveMethod == 3 || tmpApproveActionParams.ApproveAction.ApproveMethod == 4) {
				// 1. 当前节点人操作行为 = 下一步(提交) + 多人并审(ApproveMethod=3)
				// 2. 首先检查下一步node参数是否已经在当前步骤存在，如果存在说明当前人不是第一个审批，那么只需要更新审核人表中的状态
				// 3. 如果存在，同时当前人已经是最后一个审批人，那么更新参与人表状态 - 程序继续下一步
				curStepJoinUserInfoList := w.getCurStepJoinUserInfo(tmpApproveActionParams.ApproveAction.WfApproveStepCurrentId)
				// len(list)  == 0 表示第一次提交，不需要处理
				// > 0 表示并审节点已经存在，需要逐个审批
				if len(curStepJoinUserInfoList) > 0 {
					var curUserIsJoinUser bool
					for _, item := range curStepJoinUserInfoList {
						// 3. 如果存在，同时当前人已经是最后一个审批人，那么更新参与人表状态 - 程序继续下一步
						if item.FkJoinUsersId == userId {
							curUserIsJoinUser = true
							// 更新当前步骤参与审批人表状态为已审批
							_ = w.updateCurStepJoinUserStatus(item.WfApproveStepCurrentJoinUsersId, 1)
							// 记录步骤到历史表
							_ = w.insertApproveStepHistory(tmpApproveActionParams, userId, item.WfApproveStepCurrentJoinUsersId)
						}
					}
					// 当前提交用户不是参与当前步骤的审批人(例如：admin等，不允许继续操作)
					if !curUserIsJoinUser {
						return errors.New("您不在当前节点审批人列表中，不允许执行审批操作")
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
			if err = w.execSqlExpr(tmpApproveActionParams); err != nil {
				return err
			}
			// 3.记录当前步骤(参数中的下一步审批节点)信息
			var currentLastId int64 = 0 // 当前步骤表插入数据后最新id
			if err, currentLastId = w.insertCurrentApproveStep(tmpApproveActionParams, finalJoinApproveUserIds, userId); err != nil {
				return err
			} else {
				// 下一个节点参与审批人记录在当前步骤审批表中
				if err = w.insertCurrentApproveUser(currentLastId, finalJoinApproveUserIds); err != nil {
					return err
				}
			}
			// 4.记录审批流程节点、连线的操作状态参数
			if err = w.insertNodeLineStatusParams(tmpApproveActionParams); err != nil {
				return err
			}
			// 5.将正在执行的当前步骤审批信息状态更新为失效（0=已审批 1=进行中）
			if err = w.updateCurrentApproveStepStatus(tmpApproveActionParams.ApproveAction.WfApproveStepCurrentId, 0, int(userId)); err != nil {
				return err
			}
			// 6.记录历史步骤信息（包含下一步是 结束节点时自动记录结束节点的信息）
			if err = w.insertApproveStepHistory(tmpApproveActionParams, userId, currentLastId); err != nil {
				return err
			}
			//  7.记录当前流程的图数据 CurrentWfGraphData
			if err = w.insertCurrentWfGraphData(tmpApproveActionParams); err != nil {
				return err
			}

		default:

		}
	}
	return nil
}

// 获取当前步骤参与审批的人员与审批结果信息
func (w *WfApproveActionModel) getCurStepJoinUserInfo(wfApprovestepcurrentId int) (list []WfApproveCurrentStepJoinUser) {
	sql := `
	select   a.id,a.fid,  
	b.id  as   wf_approve_step_current_join_users_id,  b.fk_join_users_id, b.wf_priority, b.status
	from     tb_wf_approve_step_current  a  ,  tb_wf_approve_step_current_join_users  b
	where  
	a.id=b.fk_wf_approve_step_current_id
	and a.id=?
	and  b.status=0
	order   by  b.wf_priority  desc
	`
	_ = w.Raw(sql, wfApprovestepcurrentId).Find(&list)
	return
}

// 更新当前步骤参与审批人表状态
func (w *WfApproveActionModel) updateCurStepJoinUserStatus(wfApproveStepCurrentJoinUsersId int64, status int64) (err error) {
	sql := `
	update  tb_wf_approve_step_current_join_users  set  status=?  where  id=?
	`
	err = w.Exec(sql, status, wfApproveStepCurrentJoinUsersId).Error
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
	WHERE  FIND_IN_SET(b.id,?)
	`
	w.Raw(sql, postIds).Find(&userList)
	return
}

// 通过sql表达式获取用户
func (w *WfApproveActionModel) getUsersBySqlExpr(sqlExpr string) (userList []NodeJoinUsers) {
	// 必须是 select 开头
	if strings.HasPrefix(sqlExpr, "SELECT") || strings.HasPrefix(sqlExpr, "select") {
		w.Raw(sqlExpr).Find(&userList)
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
	return w.sortAndDeduplicateUserIds(finalJoinApproveUserIds)
}

// 将审批节点参与人的userid进行排序 + 去重
func (w *WfApproveActionModel) sortAndDeduplicateUserIds(finalJoinApproveUserIds string) (joinApproveUserIds string) {
	sql := `SELECT GROUP_CONCAT(id  ORDER BY  wf_priority  DESC  SEPARATOR ',')  AS  join_users_ids FROM tb_users  where   find_in_set(id,?)`
	_ = w.Raw(sql, finalJoinApproveUserIds).First(&joinApproveUserIds)
	return
}

// 执行后台sql表达式
func (w *WfApproveActionModel) execSqlExpr(ApproveActionParams data_type.ApproveActionParams) (err error) {
	for _, item := range ApproveActionParams.SqlExpr {
		if err = w.Exec(item.SqlCodeReplaced).Error; err != nil {
			return errors.New("后台执行sql表达式出错，请联系管理员排查日志")
		}
	}
	return nil
}

// 将下一个审批节点信息记录到 - 当前步骤记录
func (w *WfApproveActionModel) insertCurrentApproveStep(ApproveActionParams data_type.ApproveActionParams, finalJoinApproveUserIds string, approveUserId int64) (err error, lastId int64) {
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

	// 如果是开始节点提交，那么当前步骤表需呀补插一条记录，设置为失效即可，主要是获取开始节点表的id下一步使用
	sql := ""
	var tmpLastId int
	if ApproveActionParams.ApproveAction.WfAction == "wfNext" && ApproveActionParams.ApproveAction.WfNodeType == "custom-start" {
		sql = `
		insert   into   tb_wf_approve_step_current (wf_approve_no,form_id_uuid,wf_node_type,wf_cur_node_id,wf_cur_node_title,status,approve_final_users,remark) 
		select  ?,?,?,?,?,?,?,?  from   dual  where   not  exists (select 1  from  tb_wf_approve_step_current a where  a.wf_approve_no=? and  a.wf_cur_node_id=?)
		`
		err = w.Exec(sql, ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.ApproveAction.FormIdUuid,
			ApproveActionParams.ApproveAction.WfNodeType, ApproveActionParams.ApproveAction.WfNodeId,
			ApproveActionParams.ApproveAction.WfNodeTitle, 0, strconv.Itoa(ApproveActionParams.ApproveAction.WfCommitUserId), "程序自动插入开始节点",
			ApproveActionParams.ApproveAction.WfApproveNo,
			ApproveActionParams.ApproveAction.WfNodeId).Error

		if err != nil {
			return errors.New("保存当前步骤信息出错，请联系管理员排查日志"), 0
		}
		// 获取最后插入的id
		sql = "select   last_insert_id() as lastId"
		_ = w.Raw(sql).First(&tmpLastId)
		// 只有首次提交才需要给 WfApproveStepCurrentId 赋值，后续出现的撤回退回等操作，无需赋值
		if tmpLastId > 0 && ApproveActionParams.ApproveAction.WfApproveStepCurrentId == 0 {
			ApproveActionParams.ApproveAction.WfApproveStepCurrentId = tmpLastId
		}
		// 补插一条历史记录到 history 表
		w.insertApproveStepHistory(ApproveActionParams, int64(ApproveActionParams.ApproveAction.WfCommitUserId), int64(tmpLastId))
	}

	// 下一步信息就是未来的当前步骤信息
	sql = `
		INSERT INTO tb_wf_approve_step_current (fid,wf_approve_no,form_id_uuid,wf_node_type,wf_cur_node_id,wf_cur_node_title,fk_wf_design_info_id,approve_method,approve_set_user_list,approve_set_post_list,
												approve_find_user_by_sql_expr,approve_find_user_by_sql_expr_replaced,exclude_users,approve_final_users,mention_user_ids)
		values (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		`
	err = w.Exec(sql, ApproveActionParams.ApproveAction.WfApproveStepCurrentId, ApproveActionParams.ApproveAction.WfApproveNo,
		ApproveActionParams.ApproveAction.FormIdUuid,
		ApproveActionParams.NextNodeApproveParams.WfNodeType, ApproveActionParams.NextNodeApproveParams.WfNodeId,
		ApproveActionParams.NextNodeApproveParams.WfNodeTitle, ApproveActionParams.NextNodeApproveParams.FkWfDesignInfoId,
		ApproveActionParams.NextNodeApproveParams.ApproveMethod,
		tmpApproveSetUserList, tmpApproveSetPostList,
		ApproveActionParams.NextNodeApproveParams.ApproveFindUserBySqlExpr,
		ApproveActionParams.NextNodeApproveParams.ApproveFindUserBySqlExprReplaced,
		tmpExcludeUsers, finalJoinApproveUserIds, ApproveActionParams.NextNodeApproveParams.MentionUserIds).Error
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
// @ApproveActionParams 审批操作参数
// @currentApproveUser  当前审批人
// @wfApproveStepCurrentId 当前审批步骤表的Id
func (w *WfApproveActionModel) insertApproveStepHistory(ApproveActionParams data_type.ApproveActionParams, currentApproveUser, wfApproveStepCurrentId int64) (err error) {
	if ApproveActionParams.ApproveAction.WfApproveStepCurrentId > 0 {
		sql := `
	INSERT INTO tb_wf_approve_step_history (fk_wf_approve_step_current_id,wf_approve_no,wf_node_type,wf_node_id,wf_cur_node_title,is_view,fk_approve_user_id,approve_method,approve_action,approve_ideas,start_datetime)
	SELECT   a.id,a.wf_approve_no,a.wf_node_type,a.wf_cur_node_id,a.wf_cur_node_title,1,?,a.approve_method,?,?,a.created_at 
	FROM   tb_wf_approve_step_current  a   
	WHERE  a.id=? AND not exists( 
	select 1 from tb_wf_approve_step_history a where  a.fk_wf_approve_step_current_id=?  and a.wf_approve_no=?  and  a.wf_node_id=? and fk_approve_user_id=?)
	`
		err = w.Exec(sql, currentApproveUser,
			ApproveActionParams.ApproveAction.WfAction, ApproveActionParams.ApproveAction.ApproveIdeas,
			ApproveActionParams.ApproveAction.WfApproveStepCurrentId,
			ApproveActionParams.ApproveAction.WfApproveStepCurrentId, ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.ApproveAction.WfNodeId, currentApproveUser).Error
		if err != nil {
			return errors.New("保存历史步骤信息出错，请联系管理员排查日志")
		} else if ApproveActionParams.ApproveAction.ApproveMethod == 3 {
			// 并审时，一个人存在多次审批操作 - 审批意见需要更新
			sql = "update  tb_wf_approve_step_history  set  approve_ideas=?  where  fk_wf_approve_step_current_id=?  AND  wf_approve_no=?  AND wf_node_id=?"
			_ = w.Exec(sql, ApproveActionParams.ApproveAction.ApproveIdeas, wfApproveStepCurrentId, ApproveActionParams.ApproveAction.WfApproveNo, ApproveActionParams.ApproveAction.WfNodeId)
		}
		// 如果下一步是结束节点 - 那么同时将下一步的审批人也记录到历史表中
		if ApproveActionParams.NextNodeApproveParams.WfNodeType == "custom-stop" {
			// 多人并审、串申 - 如果所有参与人没有审批完成，就不能将结束节点也记录到历史表中
			if (ApproveActionParams.ApproveAction.ApproveMethod == 3 || ApproveActionParams.ApproveAction.ApproveMethod == 4) &&
				w.checkAllJoinUserApproved(int(ApproveActionParams.ApproveAction.WfApproveStepCurrentId)) == false {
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
		}

	}

	return nil
}

// 记录当前最新的流程图数据
func (w *WfApproveActionModel) insertCurrentWfGraphData(ApproveActionParams data_type.ApproveActionParams) (err error) {
	sql := `
			select  id  from  tb_wf_approve_step_current_rela_full_graph  where  wf_approve_no=?  
		`
	var lastId int64
	err = w.Raw(sql, ApproveActionParams.ApproveAction.WfApproveNo).First(&lastId).Error
	if err != nil {
		return errors.New("查询当前最新的流程图数据出错，请联系管理员排查日志")
	} else {
		if lastId == 0 {
			sql = `
				INSERT INTO tb_wf_approve_step_current_rela_full_graph (wf_approve_no,wf_graph,wf_node_set,wf_no,wf_name,wf_version,page_code)
				values (?,?,?,?,?,?,?)
				`
			err = w.Exec(sql, ApproveActionParams.ApproveAction.WfApproveNo,
				ApproveActionParams.CurrentWfGraphData.WfGraph, ApproveActionParams.CurrentWfGraphData.WfNodeSet,
				ApproveActionParams.ApproveAction.WfNo, ApproveActionParams.ApproveAction.WfName, ApproveActionParams.ApproveAction.WfVersion,
				ApproveActionParams.ApproveAction.PageCode).Error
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
