package wf_ctrl

import (
	"goskeleton/app/global/consts"
	"goskeleton/app/model/wf"
	"goskeleton/app/utils/cur_userinfo"
	"goskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type WfApproveActionCtrl struct {
}

// 1.获取当前审批步骤信息
func (w *WfApproveActionCtrl) GetCurrentStepInfo(ctx *gin.Context) {
	var approveNo = ctx.GetString(consts.ValidatorPrefix + "approve_no")
	var formPageCode = ctx.GetString(consts.ValidatorPrefix + "form_page_code")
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
