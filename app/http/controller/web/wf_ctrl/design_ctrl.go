package wf_ctrl

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/model/wf"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type WfDesignCtrl struct {
}

func (w *WfDesignCtrl) List(ctx *gin.Context) {
	var wfNoOrName = ctx.GetString(consts.ValidatorPrefix + "wf_no_or_name")
	var wfVer = ctx.GetString(consts.ValidatorPrefix + "wf_version")
	var pageNameOrCode = ctx.GetString(consts.ValidatorPrefix + "page_name_or_code")

	var limit = ctx.GetFloat64(consts.ValidatorPrefix + "limit")
	var limitStart = (ctx.GetFloat64(consts.ValidatorPrefix+"page") - 1) * limit
	M := wf.CreateWfDesignInfoFactory("")
	if counts, list := M.List(wfNoOrName, pageNameOrCode, wfVer, int(limitStart), int(limit)); counts > 0 {
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": counts, "data": list})
	} else {
		response.Fail(ctx, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}

// 新增
func (w *WfDesignCtrl) Create(ctx *gin.Context) {
	if wf.CreateWfDesignInfoFactory("").InsertData(ctx) {
		response.Success(ctx, consts.CurdStatusOkMsg, consts.CurdStatusOkCode)
	} else {
		response.Fail(ctx, consts.CurdCreatFailCode, consts.CurdCreatFailMsg, "")
	}
}

// 修改
func (w *WfDesignCtrl) Edit(ctx *gin.Context) {
	var IsUpdateExecutingWfTpl = ctx.GetFloat64(consts.ValidatorPrefix + "is_update_executing_wf_tpl")
	if res := wf.CreateWfDesignInfoFactory("").UpdateData(ctx, int(IsUpdateExecutingWfTpl)); res {
		response.Success(ctx, consts.CurdStatusOkMsg, "")
	} else {
		response.Fail(ctx, consts.CurdUpdateFailCode, consts.CurdUpdateFailMsg, "")
	}
}

// 删除
func (w *WfDesignCtrl) Destroy(ctx *gin.Context) {
	ids := ctx.GetString(consts.ValidatorPrefix + "ids")
	if wf.CreateWfDesignInfoFactory("").DeleteData(ids) {
		response.Success(ctx, consts.CurdStatusOkMsg, "")
	} else {
		response.Fail(ctx, consts.CurdDeleteFailCode, consts.CurdDeleteFailMsg, "")
	}
}

// 获取单条数据
func (w *WfDesignCtrl) GetOne(ctx *gin.Context) {
	var id = ctx.GetFloat64(consts.ValidatorPrefix + "id")

	item := wf.CreateWfDesignInfoFactory("").One(int(id))
	if item.Id > 0 {
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": 1, "data": item})
	} else {
		response.Fail(ctx, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}
