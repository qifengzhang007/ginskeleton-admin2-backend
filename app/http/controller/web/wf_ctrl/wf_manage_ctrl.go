package wf_ctrl

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/model/wf"
	"ginskeleton/app/utils/cur_userinfo"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type WfManageCtrl struct {
}

func (w *WfManageCtrl) List(ctx *gin.Context) {
	userId, _ := cur_userinfo.GetCurrentUserId(ctx)

	var title = ctx.GetString(consts.ValidatorPrefix + "title")
	var wfNo = ctx.GetString(consts.ValidatorPrefix + "wf_no")
	// wf_handler_flag  1= wait 待办  2 = boot 发起  3= join 参与
	var tags = ctx.GetString(consts.ValidatorPrefix + "tags")

	var limit = ctx.GetFloat64(consts.ValidatorPrefix + "limit")
	var limitStart = (ctx.GetFloat64(consts.ValidatorPrefix+"page") - 1) * limit
	M2 := wf.CreateWfManageModelFactory("")
	if counts, list := M2.List(userId, title, wfNo, tags, int(limitStart), int(limit)); counts > 0 {
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": counts, "data": list})
	} else {
		response.Fail(ctx, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}

func (w *WfManageCtrl) MyWaitList(ctx *gin.Context) {
	userId, _ := cur_userinfo.GetCurrentUserId(ctx)

	var limit = ctx.GetFloat64(consts.ValidatorPrefix + "limit")
	var limitStart = (ctx.GetFloat64(consts.ValidatorPrefix+"page") - 1) * limit
	M2 := wf.CreateWfManageModelFactory("")
	// 只获取我的待办列表数据
	if counts, list := M2.List(userId, "", "", "1,4", int(limitStart), int(limit)); counts > 0 {
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": counts, "data": list})
	} else {
		response.Fail(ctx, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}
