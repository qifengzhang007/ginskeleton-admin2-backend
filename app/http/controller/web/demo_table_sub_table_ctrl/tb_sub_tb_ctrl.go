package demo_table_sub_table_ctrl

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/model/demo_table_sub_table"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type TbSubTbCtrl struct{}

func (e *TbSubTbCtrl) List(ctx *gin.Context) {
	var orgPostId = ctx.GetFloat64(consts.ValidatorPrefix + "org_post_id")
	var name = ctx.GetString(consts.ValidatorPrefix + "name")
	var limit = ctx.GetFloat64(consts.ValidatorPrefix + "limit")
	var offset = (ctx.GetFloat64(consts.ValidatorPrefix+"page") - 1) * limit

	M := demo_table_sub_table.EmployeeLevelFactory("")
	if lists, counts := M.List(int(orgPostId), name, int(offset), int(limit)); counts > 0 {
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": counts, "data": lists})
	} else {
		response.Fail(ctx, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}

}

func (e *TbSubTbCtrl) Create(ctx *gin.Context) {
	M := demo_table_sub_table.EmployeeLevelFactory("")
	if M.InsertData(ctx) {
		response.Success(ctx, consts.CurdStatusOkMsg, "")
	} else {
		response.Fail(ctx, consts.CurdCreatFailCode, consts.CurdCreatFailMsg, "")
	}

}

func (e *TbSubTbCtrl) Edit(ctx *gin.Context) {
	M := demo_table_sub_table.EmployeeLevelFactory("")
	if M.UpdateData(ctx) {
		response.Success(ctx, consts.CurdStatusOkMsg, "")
	} else {
		response.Fail(ctx, consts.CurdUpdateFailCode, consts.CurdUpdateFailMsg, "")
	}

}

func (e *TbSubTbCtrl) Destroy(ctx *gin.Context) {
	ids := ctx.GetString(consts.ValidatorPrefix + "ids")
	M := demo_table_sub_table.EmployeeLevelFactory("")
	if M.DeleteData(ids) {
		response.Success(ctx, consts.CurdStatusOkMsg, "")
	} else {
		response.Fail(ctx, consts.CurdDeleteFailCode, consts.CurdDeleteFailMsg, "")
	}
}

// 根据主表id查询子表id
func (e *TbSubTbCtrl) ChildrenList(ctx *gin.Context) {
	var id = ctx.GetFloat64(consts.ValidatorPrefix + "fk_employee_level_id")
	M := demo_table_sub_table.EmployeeLevelFactory("")
	if lists, counts := M.ListForScoreDistrCtrl(int(id)); counts > 0 {
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": counts, "data": lists})
	} else {
		response.Fail(ctx, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}

}
