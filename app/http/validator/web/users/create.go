package users

import (
	"errors"
	"fmt"
	"ginskeleton/app/global/consts"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/controller/web"
	"ginskeleton/app/http/validator/core/data_transfer"
	"ginskeleton/app/utils/response"
	"strings"
	"unicode/utf8"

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

	// 校验密码长度、复杂度
	if err := CheckPasswordComplexity(s.Pass); err != nil {
		response.ValidatorError(context, err)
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

// 密码最小长度下限，配置文件设置的最小长度小于该值时，强制按照该值校验
const passLenMinLimit = 6

// CheckPasswordComplexity 按照配置文件(config.yml)中 UserPassCheckRules 设置的规则校验密码：
// 1、密码长度始终校验：长度必须 >= PassLenMin(配置值小于 6 时强制按照 6 位校验)，且不超过 PassLenMax(配置值 > 0 时才校验上限)；
// 2、Open = 1 时校验密码复杂度：HasUpper、HasLower、HasNumber、HasSpecial 值为 1 的字符类型，必须至少包含一个；
// 3、校验通过返回 nil，否则返回具体的错误提示信息（多条不满足的规则合并返回）。
func CheckPasswordComplexity(pass string) error {
	fmt.Println("pass:", pass)
	// 密码长度校验（始终生效，不受复杂度开关影响）
	passLenMin := variable.ConfigYml.GetInt("UserPassCheckRules.PassLenMin")
	if passLenMin < passLenMinLimit {
		passLenMin = passLenMinLimit
	}
	passLenMax := variable.ConfigYml.GetInt("UserPassCheckRules.PassLenMax")
	passLen := utf8.RuneCountInString(pass)

	var notPassRules []string
	if passLen < passLenMin {
		notPassRules = append(notPassRules, fmt.Sprintf("密码长度不能少于 %d 位", passLenMin))
	}
	if passLenMax > 0 && passLen > passLenMax {
		notPassRules = append(notPassRules, fmt.Sprintf("密码长度不能超过 %d 位", passLenMax))
	}

	// 密码复杂度校验，配置文件中值为 1 的字符类型，必须至少包含一个
	if variable.ConfigYml.GetInt("UserPassCheckRules.Open") == 1 {
		needUpper := variable.ConfigYml.GetInt("UserPassCheckRules.HasUpper") == 1
		needLower := variable.ConfigYml.GetInt("UserPassCheckRules.HasLower") == 1
		needNumber := variable.ConfigYml.GetInt("UserPassCheckRules.HasNumber") == 1
		needSpecial := variable.ConfigYml.GetInt("UserPassCheckRules.HasSpecial") == 1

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

		// 收集缺少的字符类型
		var lackTypes []string
		if needUpper && !hasUpper {
			lackTypes = append(lackTypes, "大写字母")
		}
		if needLower && !hasLower {
			lackTypes = append(lackTypes, "小写字母")
		}
		if needNumber && !hasDigit {
			lackTypes = append(lackTypes, "数字")
		}
		if needSpecial && !hasSpecial {
			lackTypes = append(lackTypes, "特殊字符")
		}
		if len(lackTypes) > 0 {
			notPassRules = append(notPassRules, fmt.Sprintf("密码必须包含%s，每种类型至少包含一个", strings.Join(lackTypes, "、")))
		}
	}

	if len(notPassRules) > 0 {
		return errors.New(strings.Join(notPassRules, "；"))
	}
	return nil
}
