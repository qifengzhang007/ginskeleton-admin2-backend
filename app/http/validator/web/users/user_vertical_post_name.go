package users

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/http/controller/web"
	"ginskeleton/app/http/validator/core/data_transfer"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type UserWithVerticalPostName struct {
	UserUuid string `form:"user_uuid" json:"user_uuid" binding:"required,max=100"` // 前端传递数据时数据的索引号，前端二次获取数据使用，方便更新数组
	//OrgPathInfo string `form:"org_path_info" json:"org_path_info" binding:"required,max=300"`
}

func (u UserWithVerticalPostName) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBind(&u); err != nil {
		response.ValidatorError(context, err)
		return
	}

	//  该函数主要是将本结构体的字段（成员）按照 consts.ValidatorPrefix+ json标签对应的 键 => 值 形式直接传递给下一步（控制器）
	extraAddBindDataContext := data_transfer.DataAddContext(u, consts.ValidatorPrefix, context)
	if extraAddBindDataContext == nil {
		response.ErrorSystem(context, "UserWithVerticalPostName 表单验证器json化失败", "")
	} else {
		// 验证完成，调用控制器,并将验证器成员(字段)递给控制器，保持上下文数据一致性
		(&web.Users{}).GetVerticalPostName(extraAddBindDataContext)
	}
}
