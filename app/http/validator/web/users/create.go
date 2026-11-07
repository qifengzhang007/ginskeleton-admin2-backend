package users

import (
	"errors"
	"ginskeleton/app/global/consts"
	"ginskeleton/app/http/controller/web"
	"ginskeleton/app/http/validator/core/data_transfer"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type Create struct {
	BaseField
}

// 验证器语法，参见 Register.go文件，有详细说明

func (s Create) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBind(&s); err != nil {
		response.ValidatorError(context, err)
		return
	}

	// 校验密码复杂度
	if !CheckPasswordComplexity(s.Pass) {
		response.ValidatorError(context, errors.New("密码复杂度不足，必须包含大、小写字母 + 数字+特殊字符组合，每种类型至少包含一个,长度 6 位"))
		return
	}

	//  该函数主要是将本结构体的字段（成员）按照 consts.ValidatorPrefix+ json标签对应的 键 => 值 形式直接传递给下一步（控制器）
	extraAddBindDataContext := data_transfer.DataAddContext(s, consts.ValidatorPrefix, context)
	if extraAddBindDataContext == nil {
		response.ErrorSystem(context, "UserStore表单验证器json化失败", "")
	} else {
		// 验证完成，调用控制器,并将验证器成员(字段)递给控制器，保持上下文数据一致性
		(&web.Users{}).Create(extraAddBindDataContext)
	}
}

// 要求密码必须满足以下条件：
// 大、小写字母 + 数字+特殊字符组合，每种类型至少包含一个,长度 6 位
func CheckPasswordComplexity(pass string) bool {
	// 标记四种字符类型是否至少出现一次
	var (
		hasUpper   = false // 大写字母
		hasLower   = false // 小写字母
		hasDigit   = false // 数字
		hasSpecial = false // 特殊字符
	)

	for _, c := range pass {
		switch {
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= '0' && c <= '9':
			hasDigit = true
		default:
			// 除字母和数字外的其余字符均视为特殊字符
			hasSpecial = true
		}
	}

	// 四种类型都至少包含一个才算满足复杂度要求
	return hasUpper && hasLower && hasDigit && hasSpecial
}
