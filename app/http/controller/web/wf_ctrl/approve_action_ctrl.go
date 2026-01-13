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

func (w *WfApproveActionCtrl) GetCurrentStepInfo(ctx *gin.Context) {
	var approveNo = ctx.GetString(consts.ValidatorPrefix + "approve_no")
	var formPageCode = ctx.GetString(consts.ValidatorPrefix + "form_page_code")
	userId, _ := cur_userinfo.GetCurrentUserId(ctx)

	item := wf.CreateWfApproveStepFactory("").GetCurApproveStep(approveNo, formPageCode, userId)
	if item.Id > 0 {
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": 1, "data": item})
	} else {
		response.Fail(ctx, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}
