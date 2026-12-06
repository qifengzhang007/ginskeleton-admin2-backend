package authorization

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/service/users/curd"
	userstoken "ginskeleton/app/service/users/token"
	"ginskeleton/app/utils/response"
	"strconv"
	"strings"

	"github.com/dchest/captcha"
	"github.com/gin-gonic/gin"
)

type HeaderParams struct {
	Authorization string `header:"Authorization" binding:"required,min=20"`
}

// CheckTokenAuth 检查token完整性、有效性中间件
func CheckTokenAuth() gin.HandlerFunc {
	return func(context *gin.Context) {

		headerParams := HeaderParams{}

		//  推荐使用 ShouldBindHeader 方式获取头参数
		if err := context.ShouldBindHeader(&headerParams); err != nil {
			response.TokenErrorParam(context, consts.JwtTokenMustValid+err.Error())
			return
		}
		token := strings.Split(headerParams.Authorization, " ")
		if len(token) == 2 && len(token[1]) >= 20 {
			tokenIsEffective := userstoken.CreateUserFactory().IsEffective(token[1])
			if tokenIsEffective {
				if customeToken, err := userstoken.CreateUserFactory().ParseToken(token[1]); err == nil {
					key := variable.ConfigYml.GetString("Token.BindContextKeyName")
					// token验证通过，同时绑定在请求上下文
					context.Set(key, customeToken)
				}
				context.Next()
			} else {
				response.ErrorTokenAuthFail(context)
			}
		} else {
			response.ErrorTokenBaseInfo(context)
		}
	}
}

// RefreshTokenConditionCheck 刷新token条件检查中间件，针对已经过期的token，要求是token格式以及携带的信息满足配置参数即可
func RefreshTokenConditionCheck() gin.HandlerFunc {
	return func(context *gin.Context) {
		headerParams := HeaderParams{}
		if err := context.ShouldBindHeader(&headerParams); err != nil {
			response.TokenErrorParam(context, consts.JwtTokenMustValid+err.Error())
			return
		}
		token := strings.Split(headerParams.Authorization, " ")
		if len(token) == 2 && len(token[1]) >= 20 {
			// 判断token是否满足刷新条件
			if userstoken.CreateUserFactory().TokenIsMeetRefreshCondition(token[1]) {
				context.Next()
			} else {
				response.ErrorTokenRefreshFail(context)
			}
		} else {
			response.ErrorTokenBaseInfo(context)
		}
	}
}

// casbin检查用户对应的角色权限是否允许访问接口
func CheckCasbinAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		requstUrl := c.Request.URL.Path
		method := c.Request.Method
		orgIds := curd.CreateUserCurdFactory().GetUserOrgIdsByRedis(c)
		var roleId int
		var isPass bool
		var err error
		for i := 0; i < len(orgIds); i++ {
			roleId = orgIds[i]
			isPass, err = variable.Enforcer.Enforce(strconv.Itoa(roleId), requstUrl, method)
			//fmt.Printf("Casbin权限校验参数打印：isPass:%v,角色ID：%d ,url：%s ,method: %s\n", isPass,roleId, requstUrl, method)
			if isPass == true {
				break
			}
		}

		if err != nil {
			response.ErrorCasbinAuthFail(c, err.Error())
			return
		} else if !isPass {
			response.ErrorCasbinAuthFail(c, "")
		} else {
			c.Next()
		}
	}
}

// 验证外部报表地址是否已经在本系统授权给请求用户
// 例如本系统对接的第三方报表地址，在访问时，需要第三方报表程序请求本接口，由本项目完成鉴权认证。
// 请求体为 JSON 对象数组，任一地址未授权则整体校验失败。
func CheckCasbinAuthForThridReport() gin.HandlerFunc {
	return func(c *gin.Context) {
		var requestParams []struct {
			RequestThridReportURL string `json:"request_thrid_report_url" binding:"required"`
		}
		if err := c.ShouldBindJSON(&requestParams); err != nil || len(requestParams) == 0 {
			response.ErrorCasbinAuthFail(c, "request_thrid_report_url 参数不能为空或格式错误")
			return
		}
		method := c.Request.Method
		orgIds := curd.CreateUserCurdFactory().GetUserOrgIdsByRedis(c)
		for _, requestParam := range requestParams {
			// fmt.Println("requestParam:", requestParam.RequestThridReportURL)
			var isPass bool
			for _, roleId := range orgIds {
				pass, err := variable.Enforcer.Enforce(strconv.Itoa(roleId), requestParam.RequestThridReportURL, method)
				if err != nil {
					response.ErrorCasbinAuthFail(c, "外部报表地址未被授权:"+requestParam.RequestThridReportURL)
					return
				}
				if pass {
					isPass = true
					break
				}
			}
			if !isPass {
				response.ErrorCasbinAuthFail(c, "接口["+requestParam.RequestThridReportURL+"]未被授权")
				return
			}
		}
	}
}

// CheckCaptchaAuth 验证码中间件
func CheckCaptchaAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		captchaIdKey := variable.ConfigYml.GetString("Captcha.captchaId")
		captchaValueKey := variable.ConfigYml.GetString("Captcha.captchaValue")
		captchaId := c.PostForm(captchaIdKey)
		value := c.PostForm(captchaValueKey)
		if captchaId == "" || value == "" {
			response.Fail(c, consts.CaptchaCheckParamsInvalidCode, consts.CaptchaCheckParamsInvalidMsg, "")
			return
		}
		if captcha.VerifyString(captchaId, value) {
			c.Next()
		} else {
			response.Fail(c, consts.CaptchaCheckFailCode, consts.CaptchaCheckFailMsg, "")
		}
	}
}
