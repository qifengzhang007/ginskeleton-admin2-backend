package web

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/model/index_wait_hand_msg_exclude_users"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type ExcludeUsersController struct {
}

// 1.排除人员列表（支持按用户账号、姓名模糊查询）
func (e *ExcludeUsersController) List(context *gin.Context) {
	userName := context.GetString(consts.ValidatorPrefix + "user_name")
	limit := context.GetFloat64(consts.ValidatorPrefix + "limit")
	limitStart := (context.GetFloat64(consts.ValidatorPrefix+"page") - 1) * limit

	counts, list := index_wait_hand_msg_exclude_users.CreateExcludeUsersFactory("").List(userName, int(limitStart), int(limit))
	if counts > 0 && list != nil {
		response.Success(context, consts.CurdStatusOkMsg, gin.H{"count": counts, "data": list})
	} else {
		response.Fail(context, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}

// 2.新增排除人员
func (e *ExcludeUsersController) Create(context *gin.Context) {
	if ok, msg := index_wait_hand_msg_exclude_users.CreateExcludeUsersFactory("").InsertData(context); ok {
		response.Success(context, consts.CurdStatusOkMsg, "")
	} else {
		response.Fail(context, consts.CurdCreatFailCode, consts.CurdCreatFailMsg+","+msg, "")
	}
}

// 3.更新排除人员
func (e *ExcludeUsersController) Edit(context *gin.Context) {
	if ok, msg := index_wait_hand_msg_exclude_users.CreateExcludeUsersFactory("").UpdateData(context); ok {
		response.Success(context, consts.CurdStatusOkMsg, "")
	} else {
		response.Fail(context, consts.CurdUpdateFailCode, consts.CurdUpdateFailMsg+","+msg, "")
	}
}

// 4.删除排除人员（支持批量删除，ids 为逗号分隔的记录id）
func (e *ExcludeUsersController) Destroy(context *gin.Context) {
	ids := context.GetString(consts.ValidatorPrefix + "ids")
	if index_wait_hand_msg_exclude_users.CreateExcludeUsersFactory("").DeleteData(ids) {
		response.Success(context, consts.CurdStatusOkMsg, "")
	} else {
		response.Fail(context, consts.CurdDeleteFailCode, consts.CurdDeleteFailMsg, "")
	}
}
