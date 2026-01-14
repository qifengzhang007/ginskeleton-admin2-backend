package wf

import (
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
		b.*,c.real_name  AS   fk_add_user_name
		FROM   tb_wf_approve_step_current  a , tb_wf_approve_step_current_rela_full_graph b  , tb_users  c
		WHERE 
		FIND_IN_SET(?,a.approve_final_users)
		AND a.wf_approve_no=b.wf_approve_no
		AND   b.fk_add_user_id=c.id
		a.wf_approve_no='' 
		LIMIT  1
		`
		w.Raw(sql, curUserId).First(&item)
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
func (w *WfApproveActionModel) WfAction(ctx *gin.Context) {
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
			for index, item := range nextNodeJoinUserList {
				for _, v := range ApproveActionParams.NextNodeApproveParams.ExcludeUsers {
					if v.Id == item.Id {
						nextNodeJoinUserList[index].Id = 0
					}
				}
			}
			// 最终的用户
			variable.ZapLog.Sugar().Infof("最终的用户：%#+v", nextNodeJoinUserList)

			// 退回操作
		case "wfBack":

			// 保存操作
		case "wfSave":

		default:

		}
	}
}

func (w *WfApproveActionModel) getUsersByPostIds(postIds string) (userList []NodeJoinUsers) {
	sql := `
	SELECT  a.id,a.user_name,a.real_name FROM  tb_users a  LEFT JOIN  tb_auth_post_members b ON a.id=b.fr_user_id
	WHERE  FIND_IN_SET(b.id,?)
	`
	w.Raw(sql, postIds).Find(&userList)
	return
}

func (w *WfApproveActionModel) getUsersBySqlExpr(sqlExpr string) (userList []NodeJoinUsers) {
	// 必须是 select 开头
	if strings.HasPrefix(sqlExpr, "SELECT") || strings.HasPrefix(sqlExpr, "select") {
		w.Raw(sqlExpr).Find(&userList)
	}

	return
}
