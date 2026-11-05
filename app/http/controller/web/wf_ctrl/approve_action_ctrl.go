package wf_ctrl

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/model/business_rela_wf"
	"ginskeleton/app/model/purchase_contract"
	"ginskeleton/app/model/wf"
	"ginskeleton/app/model/wf_rela_business_hook"
	"ginskeleton/app/utils/cur_userinfo"
	"ginskeleton/app/utils/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type WfApproveActionCtrl struct {
}

// 1.获取当前审批步骤信息
func (w *WfApproveActionCtrl) GetCurrentStepInfo(ctx *gin.Context) {
	var approveNo = ctx.GetString(consts.ValidatorPrefix + "approve_no")
	var formPageCode = ctx.GetString(consts.ValidatorPrefix + "form_page_code")
	// 当前登录用户id，多分支并审时用于筛选属于当前登录人的待办
	userId, _ := cur_userinfo.GetCurrentUserId(ctx)
	data := wf.CreateWfApproveActionFactory("").GetCurApproveStep(approveNo, formPageCode, userId)
	if data.WfStepItem.Id > 0 {
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": 1, "data": data})
	} else {
		response.Fail(ctx, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}

// 2.审批动作 - 处理
func (w *WfApproveActionCtrl) HandlerAction(ctx *gin.Context) {
	userId, _ := cur_userinfo.GetCurrentUserId(ctx)

	if err := wf.CreateWfApproveActionFactory("").WfAction(ctx, userId); err != nil {
		response.Fail(ctx, consts.WfApproveActionFailCode, err.Error(), "")
	} else {
		response.Success(ctx, consts.CurdStatusOkMsg, nil)
	}
}

// 保存当前审批步骤信息
func (w *WfApproveActionCtrl) SaveCurStep(ctx *gin.Context) {
	if err := wf.CreateWfApproveActionFactory("").WfSaveCurrentStepV2(ctx); err != nil {
		response.Fail(ctx, consts.WfApproveActionFailCode, err.Error(), "")
	} else {
		response.Success(ctx, consts.CurdStatusOkMsg, nil)
	}
}

// 撤回流程 、 退回发起人
func (w *WfApproveActionCtrl) WfRecall(ctx *gin.Context) {
	var backTo = ctx.GetFloat64(consts.ValidatorPrefix + "back_to")
	var currentApproveStepId = ctx.GetFloat64(consts.ValidatorPrefix + "wf_approve_step_current_id")
	var approveNo = ctx.GetString(consts.ValidatorPrefix + "wf_approve_no")
	var nodeType = ctx.GetString(consts.ValidatorPrefix + "node_type")
	var approveIdeas = ctx.GetString(consts.ValidatorPrefix + "approve_ideas")
	var mentionUserIds = ctx.GetString(consts.ValidatorPrefix + "mention_user_ids")

	if nodeType == "custom-stop" {
		response.Fail(ctx, consts.WfApproveActionFailCode, "结束节点 - 不允许操作", "")
		return
	}
	// if nodeType == "custom-start" {
	// 	response.Fail(ctx, consts.WfApproveActionFailCode, "开始节点 - 不允许操作", "")
	// 	return
	// }

	userId, _ := cur_userinfo.GetCurrentUserId(ctx)
	if int(backTo) == 0 {
		// 退回到开始节点
		if err := wf.CreateWfApproveActionFactory("").WfBackToStart(int(currentApproveStepId), int(userId), approveNo, approveIdeas, mentionUserIds); err != nil {
			response.Fail(ctx, consts.WfApproveActionFailCode, err.Error(), "")
			return
		}
	} else if int(backTo) == 1 {
		// 撤回一步
		if err := wf.CreateWfApproveActionFactory("").WfRecall(int(currentApproveStepId), approveNo, userId); err != nil {
			response.Fail(ctx, consts.WfApproveActionFailCode, err.Error(), "")
			return
		}
	}
	response.Success(ctx, consts.CurdStatusOkMsg, nil)
}

// 提交时支持加签(前置)
func (w *WfApproveActionCtrl) AdditionApproveUsers(ctx *gin.Context) {
	var wfApproveStepCurrentId = ctx.GetFloat64(consts.ValidatorPrefix + "wf_approve_step_current_id")
	var additionUserIds = ctx.GetString(consts.ValidatorPrefix + "addition_user_ids")
	var approveIdeas = ctx.GetString(consts.ValidatorPrefix + "wf_approve_ideas")
	var sqlCode = ctx.GetString(consts.ValidatorPrefix + "sql_code")
	userId, _ := cur_userinfo.GetCurrentUserId(ctx)
	if err := wf.CreateWfApproveActionFactory("").AdditionApproveUsers(int64(wfApproveStepCurrentId), userId, additionUserIds, approveIdeas, sqlCode); err != nil {
		response.Fail(ctx, consts.WfApproveActionFailCode, err.Error(), "")
		return
	}
	response.Success(ctx, consts.CurdStatusOkMsg, nil)
}

// 工作流完成后 - 抄送给其他人
func (w *WfApproveActionCtrl) WfFiinishNotice(ctx *gin.Context) {
	var wfApproveNo = ctx.GetString(consts.ValidatorPrefix + "wf_approve_no")
	var wfApproveStepCurrentId = ctx.GetFloat64(consts.ValidatorPrefix + "wf_approve_step_current_id")
	var wfNodeId = ctx.GetString(consts.ValidatorPrefix + "wf_node_id")
	var mentionUserIds = ctx.GetString(consts.ValidatorPrefix + "mention_user_ids")

	M := wf.CreateWfApproveStepHisFactory("")

	if M.WfFinishNotice(wfApproveNo, wfNodeId, mentionUserIds, int64(wfApproveStepCurrentId)) {
		response.Success(ctx, consts.CurdStatusOkMsg, nil)
		return
	}
	response.Fail(ctx, consts.WfApproveActionFailCode, "抄送失败，请联系管理员.", "")

}

// 阅读流程 - 只需要流程编号，将该流程编号下属于当前用户的知会消息全部置为已读
func (w *WfApproveActionCtrl) ReadMentionMsg(ctx *gin.Context) {
	var wfApproveNo = ctx.GetString(consts.ValidatorPrefix + "wf_approve_no")
	userId, _ := cur_userinfo.GetCurrentUserId(ctx)

	if wf.CreateWfApproveStepHisFactory("").ReadedNotice(wfApproveNo, userId) {
		response.Success(ctx, consts.CurdStatusOkMsg, nil)
		return
	}
	response.Fail(ctx, consts.WfApproveActionFailCode, "知会消息置已读失败，请联系管理员.", "")

}

// 中止流程
func (w *WfApproveActionCtrl) WfAbort(ctx *gin.Context) {
	var wfApproveCurStepId = ctx.GetFloat64(consts.ValidatorPrefix + "wf_approve_cur_step_id")
	var formIdUuid = ctx.GetString(consts.ValidatorPrefix + "form_id_uuid")
	var pageCode = ctx.GetString(consts.ValidatorPrefix + "page_code")
	M := wf.CreateWfApproveActionFactory("")
	if err := wf_rela_business_hook.AbortApprove(M.DB, int(wfApproveCurStepId), formIdUuid, pageCode); err != nil {
		response.Fail(ctx, consts.WfApproveActionFailCode, err.Error(), "")
		return
	}
	response.Success(ctx, "流程终止成功", nil)
}

func (w *WfApproveActionCtrl) GetBusinessOneItem(ctx *gin.Context) {
	var pageCode = ctx.GetString(consts.ValidatorPrefix + "form_page_code")
	var formIdUuid = ctx.GetString(consts.ValidatorPrefix + "form_id_uuid")
	tempId, _ := strconv.Atoi(formIdUuid)
	switch pageCode {
	case "LeaveRequestForm":
		count, list := business_rela_wf.CreateLeaveRequestFactory("").List(tempId, "", 0, 0)
		if count > 0 {
			response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": 1, "data": list[0]})
			return
		}
		// 采购合同审批查询单条记录
	case "PurchaseContractForm":
		M := purchase_contract.PurchaseContractFactory("")
		if counts, list := M.List(tempId, "", 0, 0, 0); counts > 0 {
			response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": counts, "data": list[0]})
			return
		}

		// 其他被审批的业务表单依次类推实现单条数据查询即可
	case "otherBusinessCode":
	default:
		//
	}

	response.Fail(ctx, consts.CurdSelectFailCode, "formPageCode:"+pageCode+" 没有实现单条业务数据查询功能，请必须实现，否则无法追踪流程.", "")
}

// 1.流程干预 - 根据流程审批编号查询该流程可以被干预的所有审批节点
func (w *WfApproveActionCtrl) GetWfApproveStepsByApproveNo(ctx *gin.Context) {
	var approveNo = ctx.GetString(consts.ValidatorPrefix + "approve_no")
	list := wf.CreateWfApproveActionFactory("").GetWfApproveStepsByApproveNo(approveNo)
	if len(list) > 0 {
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": len(list), "data": list})
	} else {
		response.Fail(ctx, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}

// 2.流程干预 - 根据前端选中步骤的id，查询该步骤已有的审批人信息、审批状态等
func (w *WfApproveActionCtrl) GetCurrentStepJoinUsers(ctx *gin.Context) {
	var currentStepId = ctx.GetFloat64(consts.ValidatorPrefix + "wf_approve_step_current_id")
	list := wf.CreateWfApproveActionFactory("").GetCurrentStepJoinUsersByStepId(int(currentStepId))
	if len(list) > 0 {
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": len(list), "data": list})
	} else {
		response.Fail(ctx, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}

// 3.流程干预 - 干预确认(参数使用json方式一次性提交，参考 HandlerAction 的整体提交方式)
func (w *WfApproveActionCtrl) Intervention(ctx *gin.Context) {
	// 当前登录用户id，即执行干预操作的管理员id
	userId, _ := cur_userinfo.GetCurrentUserId(ctx)
	if err := wf.CreateWfApproveActionFactory("").Intervention(ctx, userId); err != nil {
		response.Fail(ctx, consts.WfApproveActionFailCode, err.Error(), "")
		return
	}
	response.Success(ctx, consts.CurdStatusOkMsg, nil)
}

// 删除流程审批信息
func (w *WfApproveActionCtrl) WfDestroy(ctx *gin.Context) {
	var wfApproveNo = ctx.GetString(consts.ValidatorPrefix + "wf_approve_no")
	var formIdUuid = ctx.GetString(consts.ValidatorPrefix + "form_id_uuid")
	var pageCode = ctx.GetString(consts.ValidatorPrefix + "page_code")
	M := wf.CreateWfApproveActionFactory("")
	if err := M.DestroyByApproveNo(pageCode, formIdUuid, wfApproveNo); err != nil {
		response.Fail(ctx, consts.WfApproveActionFailCode, err.Error(), "")
		return
	}
	response.Success(ctx, "删除流程审批信息成功,业务数据状态已重置.", nil)
}
