package wf

import (
	"ginskeleton/app/global/variable"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
)

// 匹配 sql_code 中待替换的表达式：${表名.字段名}
// $ 与 { 之间、${ 后、} 前、以及 表名与字段名 前后均允许出现空白字符
var sqlPlaceholderRegexp = regexp.MustCompile(`\$\s*\{\s*(\w+)\s*\.\s*(\w+)\s*\}`)

// quoteSqlString 为字符串值包裹单引号，并将值内部的单引号转义为两个单引号，避免sql语法错误
func quoteSqlString(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// ReplaceSqlPlaceholder 将 sql_code 中形如 ${tb_wf_approve_step_current.字段名} 的表达式
// 替换为当前步骤记录(item)中的实际字段值：
//   - 数值型字段(id、fid、approve_method)直接替换，不加引号
//   - 字符串型字段(wf_title、form_id_uuid等)替换后自动包裹单引号并转义
//   - 未定义的表达式原样保留，并记录警告日志
func ReplaceSqlPlaceholder(sqlCode string, item TimerNode) string {
	values := map[string]string{
		// 数值型：不加引号
		"tb_wf_approve_step_current.id":             strconv.FormatInt(item.Id, 10),
		"tb_wf_approve_step_current.fid":            strconv.FormatInt(item.Fid, 10),
		"tb_wf_approve_step_current.approve_method": strconv.Itoa(item.ApproveMethod),
		// 字符串型：加引号并转义
		"tb_wf_approve_step_current.wf_title":            quoteSqlString(item.WfTitle),
		"tb_wf_approve_step_current.wf_sub_title":        quoteSqlString(item.WfSubTitle),
		"tb_wf_approve_step_current.wf_approve_no":       quoteSqlString(item.WfApproveNo),
		"tb_wf_approve_step_current.wf_page_code":        quoteSqlString(item.WfPageCode),
		"tb_wf_approve_step_current.form_id_uuid":        quoteSqlString(item.FormIdUuid),
		"tb_wf_approve_step_current.wf_node_type":        quoteSqlString(item.WfNodeType),
		"tb_wf_approve_step_current.wf_cur_node_id":      quoteSqlString(item.WfCurNodeId),
		"tb_wf_approve_step_current.wf_cur_node_title":   quoteSqlString(item.WfCurNodeTitle),
		"tb_wf_approve_step_current.approve_method_name": quoteSqlString(item.ApproveMethodName),
	}
	return sqlPlaceholderRegexp.ReplaceAllStringFunc(sqlCode, func(expr string) string {
		sub := sqlPlaceholderRegexp.FindStringSubmatch(expr)
		key := sub[1] + "." + sub[2] // 表名.字段名，去掉表达式中夹杂的空白字符
		if v, ok := values[key]; ok {
			return v
		}
		variable.ZapLog.Warn("sql事件中存在未定义的表达式，已原样保留：", zap.String("expr", expr))
		return expr
	})
}

// 定时节点  - 处理定时节点提交到下一步(wfNext)的事件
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
	a.wf_version,
	a.form_id_uuid,a.wf_node_type,a.wf_cur_node_id,a.wf_cur_node_title,a.approve_method,
	(CASE a.approve_method WHEN  1 THEN '单人单审' WHEN 2 THEN '多人单审' WHEN 3 THEN '多人并审' WHEN 4 THEN '多人串审' ELSE '未知审批方式' END) AS approve_method_name,
	a.approve_set_user_list,a.updated_at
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

			// 4. 根据定时节点的nodeId - 解析出该节点的延时时间（分钟）
			delayMinutes := GetNodeDelayMinutesByNodeId(item.WfCurNodeId, eleEvent)

			// 5. 判断延迟节点是否满足执行条件
			// item.UpdatedAt 表示延迟节点生成时间，在此基础上延时 delayMinutes 分钟后到期执行
			// 到期剩余分钟数 remainMinutes = item.UpdatedAt + delayMinutes - time.Now()
			// 仅 -10 < remainMinutes < 0 满足执行条件(定时任务只捞取短期过期的任务，过期超过10分钟的不再执行)：
			//   remainMinutes >= 0 表示延时未到期；remainMinutes <= -10 表示过期太久
			// 两种情况均 continue 处理下一个流程单，当前流程待处理表单不做后续处理
			updatedAt, err := parseMysqlDatetime(item.UpdatedAt)
			if err != nil {
				reason := "定时节点生成时间(updated_at)格式解析失败，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.Error(err), zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}
			remainMinutes := time.Until(updatedAt.Add(time.Duration(delayMinutes) * time.Minute)).Minutes()
			if remainMinutes > 0 || remainMinutes <= -10 {
				reason := "定时节点 - 未到期或已过期超过10分钟不做处理,当前流程单："
				variable.ZapLog.Info(reason,
					zap.String("wf_approve_no", item.WfApproveNo),
					zap.Float64("remain_minutes", remainMinutes),
					zap.Int("delay_minutes", delayMinutes),
					zap.Any("curStep", item))
				if remainMinutes <= -10 {
					w.updateTimerStepFailReason("该定时节点 - 已过期过期10分钟，不做处理", item.Id)
				}
				continue
			}

			sqlEvent := GetAllSqlEventByNodeId(autoCommitAction, item.WfCurNodeId, graph, eleEvent)
			_, lines := GetApproveNodeLinesByNodeId(autoCommitAction, item.WfCurNodeId, graph)
			for _, item := range lines {
				lineSqlEvent := GetAllSqlEventByNodeId(autoCommitAction, item, graph, eleEvent)
				sqlEvent = append(sqlEvent, lineSqlEvent...)
			}
			// variable.ZapLog.Info("sqlEvent信息", zap.Any("sqlEvent", sqlEvent))
			// variable.ZapLog.Info("NodeEventExecSort信息", zap.Any("sqlNodeEventExecSortEvent", eleEvent.WfNodeSet.NodeEventExecSort))

			// 将流程设计图连接线的优先级更新到审批节点的 sort 字段上
			for _, item := range eleEvent.WfNodeSet.NodeEventExecSort {
				for index2, item2 := range sqlEvent {
					// 不是连接线节点(审批节点), 那么将审批节点的优先级设置为999 polyline
					if !strings.HasPrefix(sqlEvent[index2].EventType, "polyline") {
						if sqlEvent[index2].EventType == "wfNext" {
							sqlEvent[index2].Sort = 999
						}
						if sqlEvent[index2].EventType == "wfLeave" {
							sqlEvent[index2].Sort = 990
						}

					}
					// 这里流程设计图中的配置值，更新事件优先级
					if item2.NodeId == item.NodeID {
						sqlEvent[index2].Sort = item.Sort
					}
				}
			}
			// 按照 sort 倒序排序，Sort值越大，优先级越高，放在数组前面
			sort.Slice(sqlEvent, func(i, j int) bool {
				return sqlEvent[i].Sort > sqlEvent[j].Sort
			})

			// 定时节点的sql事件执行之前-必须要检查下一个节点相关的审批人是否存在，不存在就在当前审批步骤备注相关异常
			nextNodeLineId := ""
			for i := len(sqlEvent) - 1; i >= 0; i-- {
				if sqlEvent[i].EventType == autoCommitAction {
					if strings.HasPrefix(sqlEvent[i].NodeId, "polyline") {
						nextNodeLineId = sqlEvent[i].NodeId
						break
					}
				}
			}
			// 执行定时节点sql事件之前-必须先做三件事
			//1、根据定时节点到下一个节点的连接线 - 获取下一个审批节点
			//2、根据下一个审批节点 - 获取绑定发的审批人
			//3、将审批人模板中的表达式替换为具体的审批人列表
			// 当前定时节点到下一步的连接线 如果是空的，那么在当前流程更新，异常信息，处理下一个待办即可
			if nextNodeLineId == "" {
				reason := "定时节点的获取到下一个审批节点的连接线为空，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}
			nextApproveNodeId := w.GetNextApproveNodeIdByCurNodeRelaLine(nextNodeLineId, graph)
			if nextApproveNodeId == "" {
				reason := "定时节点的获取到下一个审批节点nodeid为空，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}

			// 解析下一个审批节点的类型、标题(用于插入当前步骤表、历史表)
			nextNodeType, nextNodeTitle := getNodeTypeAndTitleById(nextApproveNodeId, graph)
			// 定时节点第一阶段仅支持流转到普通审批节点(custom-approve)、结束节点(custom-stop)，不支持分支、合并等其他节点类型
			if nextNodeType != "custom-approve" && nextNodeType != "custom-stop" {
				reason := "定时节点连接的下一个节点类型暂不支持自动流转，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.String("nextNodeType", nextNodeType), zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}

			nextNodeConfig := GetNextApproveNodeInfoByLineId(nextApproveNodeId, eleEvent)
			nextNodeConfig.ApproveUsers.FindUserBySqlExprReplace = ReplaceSqlPlaceholder(nextNodeConfig.ApproveUsers.FindUserBySqlExpr, item)
			variable.ZapLog.Info("定时节点的获取到下一个审批节点审批人表达式：", zap.Any("nextNodeConfig", nextNodeConfig))
			joinAppeoveUserIds := w.GetNextApproveNodeInfoByLineId(nextNodeConfig, item.WfApproveNo)
			variable.ZapLog.Info("定时节点的获取到下一个审批节点审批人ids：", zap.String("joinAppeoveUserIds", joinAppeoveUserIds))

			// 普通审批节点必须解析出参与审批人，否则暂停处理；结束节点(custom-stop)无审批人配置，允许为空
			if joinAppeoveUserIds == "" && nextNodeType != "custom-stop" {
				reason := "定时节点连接的下一个审批节点相关审批人ids为空，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}
			// 结束节点没有配置审批人时，使用流程发起人兜底(与交互式审批提交到结束节点的数据形态保持一致)
			if nextNodeType == "custom-stop" && joinAppeoveUserIds == "" {
				if commitUserId := w.getWfCommitUserIdByApproveNo(item.WfApproveNo); commitUserId > 0 {
					joinAppeoveUserIds = strconv.Itoa(commitUserId)
				}
			}

			// ==================================================================================
			// 定时节点自动流转 - 核心处理逻辑开始(全部操作针对 tb_wf_ 开头的流程表，单条sql执行出错
			// 只记录日志并暂停当前流程处理，不影响其他流程)
			// ==================================================================================

			// 步骤1、依次执行定时节点、连接线上绑定的全部sql事件
			// (sqlEvent 已按优先级排序，sql_code 中的 ${表名.字段名} 占位符替换为当前步骤记录的实际值)
			execSqlEventFailed := false
			for _, eventItem := range sqlEvent {
				realSql := ReplaceSqlPlaceholder(eventItem.SqlCode, item)
				if len(realSql) > 5 {
					variable.ZapLog.Info("定时节点开始执行sql事件：", zap.String("eventType", eventItem.EventType), zap.String("sql", realSql))
					if err := w.Exec(realSql).Error; err != nil {
						variable.ZapLog.Error("定时节点执行sql事件出错，当前节点暂停处理", zap.String("eventType", eventItem.EventType), zap.String("sql", realSql), zap.Error(err))
						execSqlEventFailed = true
						break
					}
				}
			}
			if execSqlEventFailed {
				w.updateTimerStepFailReason("定时节点执行sql事件出错，当前节点暂停处理", item.Id)
				continue
			}

			// 步骤2、将下一个节点作为当前审批步骤插入 tb_wf_approve_step_current(含审批人配置快照)
			// 保留防重复插入设计：定时任务中途失败重试时，避免重复插入下一个节点记录
			sqlInsertNextStep := `
			INSERT INTO tb_wf_approve_step_current (fid,wf_approve_no,wf_version,form_id_uuid,wf_node_type,wf_cur_node_id,wf_cur_node_title,fk_wf_design_info_id,approve_method,approve_set_user_list,approve_set_post_list,
													approve_find_user_by_sql_expr,approve_find_user_by_sql_expr_replaced,exclude_users,approve_final_users,status,wf_title,wf_sub_title)
			SELECT  ?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?   FROM   DUAL   WHERE  NOT  EXISTS (
			    SELECT 1  FROM   tb_wf_approve_step_current a WHERE  a.wf_approve_no=?  AND   a.wf_cur_node_id=?  AND  a.status=1
			)
			`
			resultInsertNextStep := w.Debug().Exec(sqlInsertNextStep,
				item.Id, // fid=定时节点当前步骤id
				item.WfApproveNo, item.WfVersion, item.FormIdUuid,
				nextNodeType, nextApproveNodeId, nextNodeTitle,
				0, // fk_wf_design_info_id
				nextNodeConfig.ApproveMethod,
				nodeUserItemIds(nextNodeConfig.ApproveUsers.SetUserList),
				nodePostItemIds(nextNodeConfig.ApproveUsers.SetPostList),
				nextNodeConfig.ApproveUsers.FindUserBySqlExpr,
				nextNodeConfig.ApproveUsers.FindUserBySqlExprReplace,
				nodeUserItemIds(nextNodeConfig.ExcludeUsers),
				joinAppeoveUserIds, // 最终审批人ids(已排序+去重)
				1,                  // status=1 进行中(结束节点同样保持1，参考交互式审批)
				item.WfTitle, item.WfSubTitle,
				item.WfApproveNo, nextApproveNodeId,
			)
			if resultInsertNextStep.Error != nil {
				reason := "定时节点流转：插入下一个节点到当前步骤表出错，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.Error(resultInsertNextStep.Error), zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}
			// 获取新插入的下一个节点步骤id；防重复插入未生效时(定时任务重试场景)，查询已存在记录id继续后续步骤
			var nextStepCurrentId int
			if resultInsertNextStep.RowsAffected == 0 {
				_ = w.Raw("SELECT id FROM tb_wf_approve_step_current WHERE wf_approve_no=? AND wf_cur_node_id=? AND status=1",
					item.WfApproveNo, nextApproveNodeId).First(&nextStepCurrentId).Error
			} else {
				_ = w.Raw("SELECT last_insert_id() AS lastId").First(&nextStepCurrentId).Error
			}
			if nextStepCurrentId <= 0 {
				reason := "定时节点流转：获取下一个节点步骤id出错，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}

			// 步骤3、下一个节点的参与审批人写入当前步骤审批人表 tb_wf_approve_step_current_join_users
			// (joinAppeoveUserIds 已解析完毕，直接使用；结束节点审批人可能为空，跳过)
			if joinAppeoveUserIds != "" && nextStepCurrentId > 0 {
				var nextStepJoinUserList []NodeJoinUsers
				sqlQueryNextStepUsers := `SELECT a.id,a.user_name,a.real_name FROM tb_users a WHERE FIND_IN_SET(a.id,?) ORDER BY a.wf_priority DESC`
				if err := w.Raw(sqlQueryNextStepUsers, joinAppeoveUserIds).Find(&nextStepJoinUserList).Error; err != nil {
					reason := "定时节点流转：查询下一个节点审批人出错，当前节点暂停处理"
					variable.ZapLog.Error(reason, zap.Error(err), zap.Any("curStep", item))
					w.updateTimerStepFailReason(reason, item.Id)
					continue
				}
				sqlInsertJoinUser := `INSERT INTO tb_wf_approve_step_current_join_users (fk_wf_approve_step_current_id,fk_join_users_id) VALUES (?,?)`
				insertJoinUserFailed := false
				for _, userItem := range nextStepJoinUserList {
					if err := w.Exec(sqlInsertJoinUser, nextStepCurrentId, userItem.Id).Error; err != nil {
						variable.ZapLog.Error("定时节点流转：插入下一个节点审批人出错，当前节点暂停处理", zap.Error(err), zap.Any("curStep", item))
						insertJoinUserFailed = true
						break
					}
				}
				if insertJoinUserFailed {
					w.updateTimerStepFailReason("定时节点流转：插入下一个节点审批人出错，当前节点暂停处理", item.Id)
					continue
				}
			}

			// 步骤4、记录节点、连线的操作状态参数 tb_wf_approve_node_line_status_params
			// 处理顺序：定时节点(已通过passed) → 定时节点出线(已通过passed) → 下一个节点
			if err := w.upsertNodeLineStatus(item.WfApproveNo, item.WfNodeType, item.WfCurNodeId, "passed"); err != nil {
				reason := "定时节点流转：记录定时节点状态参数出错，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.Error(err), zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}
			if err := w.upsertNodeLineStatus(item.WfApproveNo, "polyline", strings.TrimPrefix(nextNodeLineId, "polyline"), "passed"); err != nil {
				reason := "定时节点流转：记录连接线状态参数出错，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.Error(err), zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}
			// 下一个节点状态：普通审批节点=进行中passing；结束节点=已通过passed(流程已结束，无需再流转)
			nextNodeStatus := "passing"
			if nextNodeType == "custom-stop" {
				nextNodeStatus = "passed"
			}
			if err := w.upsertNodeLineStatus(item.WfApproveNo, nextNodeType, nextApproveNodeId, nextNodeStatus); err != nil {
				reason := "定时节点流转：记录下一个节点状态参数出错，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.Error(err), zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}

			// 步骤5、定时节点当前步骤状态更新为失效 tb_wf_approve_step_current.status：1=进行中 → 0=已审批
			// 同时将该步骤关联的全部审批人状态更新为已审批(定时节点由系统驱动，无需人工审批)
			sqlDisableJoinUsers := `UPDATE tb_wf_approve_step_current_join_users SET status=1 WHERE fk_wf_approve_step_current_id=?`
			if err := w.Exec(sqlDisableJoinUsers, item.Id).Error; err != nil {
				reason := "定时节点流转：更新定时节点审批人状态出错，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.Error(err), zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}
			sqlDisableTimerStep := `UPDATE tb_wf_approve_step_current SET status=0,updated_at=NOW() WHERE id=?`
			if err := w.Exec(sqlDisableTimerStep, item.Id).Error; err != nil {
				reason := "定时节点流转：更新定时节点步骤状态出错，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.Error(err), zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}

			// 步骤6、定时节点审批记录写入历史表 tb_wf_approve_step_history
			// 定时节点无用户上下文，操作人取该节点配置的审批人列表第一个，未配置审批人时为0
			sqlInsertTimerHistory := `
			INSERT INTO tb_wf_approve_step_history (fk_wf_approve_step_current_id,wf_approve_no,wf_node_type,wf_node_id,wf_cur_node_title,is_view,fk_approve_user_id,approve_method,approve_action,approve_ideas,start_datetime)
			SELECT  a.id,a.wf_approve_no,a.wf_node_type,a.wf_cur_node_id,a.wf_cur_node_title,1,substring_index(a.approve_final_users,',',1),a.approve_method,?,?,a.created_at
			FROM  tb_wf_approve_step_current  a  WHERE  a.id=?
			`
			if err := w.Exec(sqlInsertTimerHistory, autoCommitAction, "定时节点到期，系统自动流转", item.Id).Error; err != nil {
				reason := "定时节点流转：写入定时节点历史步骤出错，当前节点暂停处理"
				variable.ZapLog.Error(reason, zap.Error(err), zap.Any("curStep", item))
				w.updateTimerStepFailReason(reason, item.Id)
				continue
			}
			// 更新历史表审批人的部门信息(方便历史步骤界面直接显示)
			var timerHistoryLastId int
			_ = w.Raw("SELECT last_insert_id() AS lastId").First(&timerHistoryLastId).Error
			if timerHistoryLastId > 0 {
				sqlUpdateHistoryUserInfo := `
				UPDATE tb_wf_approve_step_history a LEFT JOIN tb_users b ON a.fk_approve_user_id=b.id
				SET approve_user_info=concat(b.HR_DEPT_NAME,' / ',b.HR_SUB_DEPT_NAME)
				WHERE a.id=?
				`
				if err := w.Exec(sqlUpdateHistoryUserInfo, timerHistoryLastId).Error; err != nil {
					variable.ZapLog.Error("定时节点流转：更新历史步骤审批人部门信息出错", zap.Error(err), zap.Any("curStep", item))
				}
			}

			// 步骤7、下一个节点为结束节点(custom-stop) - 结束节点记录同步写入历史表，流程正常结束
			// (tb_wf_approve_step_current 中结束节点步骤记录 status=1 保持不变，无需更新)
			if nextNodeType == "custom-stop" {
				sqlInsertStopHistory := `
			INSERT INTO tb_wf_approve_step_history (fk_wf_approve_step_current_id,wf_approve_no,wf_node_type,wf_node_id,wf_cur_node_title,is_view,fk_approve_user_id,approve_method,approve_action,approve_ideas)
			SELECT  ?, a.wf_approve_no,a.wf_node_type,a.wf_cur_node_id,a.wf_cur_node_title,1,substring_index(a.approve_final_users,',',1),1,'wfFinish','审批结束'
			FROM  tb_wf_approve_step_current  a  WHERE  a.id=?
				`
				if err := w.Exec(sqlInsertStopHistory, nextStepCurrentId, nextStepCurrentId).Error; err != nil {
					reason := "定时节点流转：写入结束节点历史步骤出错，当前节点暂停处理"
					variable.ZapLog.Error(reason, zap.Error(err), zap.Any("curStep", item))
					w.updateTimerStepFailReason(reason, item.Id)
					continue
				}
			}

			variable.ZapLog.Info("定时节点自动流转处理完成", zap.String("wf_approve_no", item.WfApproveNo),
				zap.Int64("timer_step_id", item.Id), zap.String("next_node_id", nextApproveNodeId), zap.Int("next_step_current_id", nextStepCurrentId))

		}
	}

}

// updateTimerStepFailReason 定时节点自动流转失败时 - 将失败原因写入当前步骤表的审批意见(approve_ideas)字段
// 格式：失败原因 + 当前审批步骤id，方便用户在前端界面的当前步骤中直接查看无法自动提交到下一步的具体原因
// @reason 失败原因(即 variable.ZapLog.Error 的提示信息)
// @wfApproveStepCurrentId 当前审批步骤表id(定时节点所在步骤)
func (w *WfApproveActionModel) updateTimerStepFailReason(reason string, wfApproveStepCurrentId int64) {
	approveIdeas := reason + "，当前审批步骤id " + strconv.FormatInt(wfApproveStepCurrentId, 10)
	sql := `UPDATE tb_wf_approve_step_current SET approve_ideas=?,updated_at=NOW() WHERE id=?`
	_ = w.Exec(sql, approveIdeas, wfApproveStepCurrentId)
}

// parseMysqlDatetime 解析 MySQL DATETIME 字符串为 time.Time
// 数据库连接串未开启 parseTime，Raw 查询扫描到 string 后为 MySQL 原生格式：
// "2006-01-02 15:04:05"，DATETIME(N) 精度字段可能带小数秒，逐个布局尝试解析，时区取服务器本地时间(与连接串 loc=Local 一致)
func parseMysqlDatetime(s string) (t time.Time, err error) {
	s = strings.TrimSpace(s)
	layouts := []string{
		"2006-01-02 15:04:05.999999",    // 带小数秒(毫秒/微秒精度，小数部分可选)
		"2006-01-02 15:04:05",           // 秒精度
		"2006-01-02 15:04:05 -0700 MST", // time.Time 默认字符串格式(兜底)
	}
	for _, layout := range layouts {
		if t, err = time.ParseInLocation(layout, s, time.Local); err == nil {
			return
		}
	}
	return
}

// 根据流程事件中的审批节点参与人配置 - 解析出具体的审批人列表/userIds
// 定时节点由后台驱动、无用户上下文：占位用户 wf-commit-username(流程发起人)只能通过流程编号从历史步骤表解析
// @params nodeConfig 审批节点参与人配置(含审批人设置、排除用户)
// @params wfApproveNo 流程编号(解析 wf-commit-username 时用于查询流程发起人)
// @return joinAppeoveUserIds 审批人列表/userIds
func (w *WfApproveActionModel) GetNextApproveNodeInfoByLineId(nodeConfig NodeJoinUsersConfig, wfApproveNo string) (joinAppeoveUserIds string) {
	return w.collectApproveUserIds(ApproveUsersParams{
		SetUserList:       nodeConfig.ApproveUsers.SetUserList,
		SetPostList:       nodeConfig.ApproveUsers.SetPostList,
		FindUserBySqlExpr: nodeConfig.ApproveUsers.FindUserBySqlExprReplace,
		ExcludeUsers:      nodeConfig.ExcludeUsers,
		WfCommitUserId:    w.getWfCommitUserIdByApproveNo(wfApproveNo),
	})
}

// 通过流程编号查询流程发起人id
// 定时节点由后台驱动、无用户上下文，发起人只能从历史步骤表(开始节点的审批人)解析
func (w *WfApproveActionModel) getWfCommitUserIdByApproveNo(wfApproveNo string) (wfCommitUserId int) {
	sql := `
	SELECT  b.id
	FROM  tb_wf_approve_step_history  a  LEFT  JOIN  tb_users  b  ON  a.fk_approve_user_id=b.id
	WHERE  a.wf_approve_no=?  AND  a.wf_node_type='custom-start'
	ORDER  BY  a.id  ASC  LIMIT  1
	`
	w.Raw(sql, wfApproveNo).First(&wfCommitUserId)
	return
}

// 定时节点 - 提交到下一个节点时 - 第一阶段只支持普通审批节点即可，不支持分支、合并节点。否则后台处理逻辑相当复杂。

// 根据当前审批节点的连接线 - 解析出下一个审批节点id
func (w *WfApproveActionModel) GetNextApproveNodeIdByCurNodeRelaLine(nodeLineId string, wfGraph ApproveNodes) (targetNodeId string) {
	for _, item := range wfGraph.Edges {
		if strings.HasSuffix(nodeLineId, item.Id) {
			targetNodeId = item.TargetNodeId
			break
		}
	}
	return
}

// 根据节点id从流程设计图中解析节点的类型、标题
// 用于定时节点流转时确定下一个节点的完整信息(节点id在图中为原始uuid，兼容可能存在的类型前缀，因此用 HasSuffix 兜底匹配)
func getNodeTypeAndTitleById(nodeId string, wfGraph ApproveNodes) (nodeType, nodeTitle string) {
	for _, node := range wfGraph.Nodes {
		if node.ID == nodeId || strings.HasSuffix(node.ID, nodeId) {
			return node.Type, node.Text.Value
		}
	}
	return
}

// nodeUserItemIds 将节点配置的用户列表拼接为 "id,id,id" 形式的字符串(用于当前步骤表配置快照字段)
func nodeUserItemIds(list []NodeUserItem) string {
	ids := ""
	for _, item := range list {
		ids += strconv.Itoa(item.Id) + ","
	}
	return strings.TrimRight(ids, ",")
}

// nodePostItemIds 将节点配置的岗位列表拼接为 "id,id,id" 形式的字符串(用于当前步骤表配置快照字段)
func nodePostItemIds(list []NodePostItem) string {
	ids := ""
	for _, item := range list {
		ids += strconv.Itoa(item.Id) + ","
	}
	return strings.TrimRight(ids, ",")
}

// upsertNodeLineStatus 记录节点、连线的操作状态参数 tb_wf_approve_node_line_status_params
// 不存在则插入、存在则更新状态(参考交互式审批 insertNodeLineStatusParams 的处理逻辑)
func (w *WfApproveActionModel) upsertNodeLineStatus(approveNo, nodeType, eleId, status string) (err error) {
	sqlInsert := `
	INSERT INTO tb_wf_approve_node_line_status_params (approve_no,node_type,ele_id,status)
	SELECT  ? , ? , ? , ?  FROM   DUAL    WHERE not  exists(
		SELECT 1  FROM tb_wf_approve_node_line_status_params b WHERE  b.approve_no=?  AND  b.node_type=?  AND  b.ele_id=?
		  )
	`
	if err = w.Exec(sqlInsert, approveNo, nodeType, eleId, status, approveNo, nodeType, eleId).Error; err != nil {
		return
	}
	sqlUpdate := `
	UPDATE tb_wf_approve_node_line_status_params  SET status=?
	WHERE approve_no=?  and  node_type=?  and  ele_id=?
	`
	return w.Exec(sqlUpdate, status, approveNo, nodeType, eleId).Error
}
