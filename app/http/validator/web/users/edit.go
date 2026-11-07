package users

import (
	"errors"
	"ginskeleton/app/global/consts"
	"ginskeleton/app/http/controller/web"
	"ginskeleton/app/http/validator/core/data_transfer"
	"ginskeleton/app/http/validator/web/auth/common_data_type"
	"ginskeleton/app/utils/response"
	"strings"

	"github.com/gin-gonic/gin"
)

type Edit struct {
	BaseField
	common_data_type.Id
}

// 验证器语法，参见 Register.go文件，有详细说明

func (u Edit) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBind(&u); err != nil {
		response.ValidatorError(context, err)
		return
	}

	// 校验密码复杂度
	if !CheckPasswordComplexity(u.Pass) {
		response.ValidatorError(context, errors.New("密码复杂度不足，必须包含大、小写字母 + 数字+特殊字符组合，每种类型至少包含一个,长度 6 位"))
		return
	}

	//  该函数主要是将本结构体的字段（成员）按照 consts.ValidatorPrefix+ json标签对应的 键 => 值 形式直接传递给下一步（控制器）
	extraAddBindDataContext := data_transfer.DataAddContext(u, consts.ValidatorPrefix, context)
	if extraAddBindDataContext == nil {
		response.ErrorSystem(context, "UserUpdate表单验证器json化失败", "")
	} else {
		// 验证完成，调用控制器,并将验证器成员(字段)递给控制器，保持上下文数据一致性
		if strings.HasPrefix(context.Request.RequestURI, "/admin/users/personal_edit") {
			(&web.Users{}).EditPersonalInfo(extraAddBindDataContext)
		} else {
			(&web.Users{}).Edit(extraAddBindDataContext)
		}
	}
}
