package operate_log

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/http/controller/web/auth"
	"ginskeleton/app/http/validator/core/data_transfer"
	"ginskeleton/app/http/validator/web/auth/common_data_type"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type OperateLogList struct {
	UserName string `form:"user_name" json:"user_name"` // 关键词，模糊匹配：用户账号、url、form、body 参数
	Url      string `form:"url" json:"url"`             // 关键词，模糊匹配：用户名、url、form、body 参数
	Params   string `form:"params" json:"params"`       // 关键词，模糊匹配：用户名、url、form、body 参数
	common_data_type.Page
}

// 验证器语法，参见 Register.go文件，有详细说明
func (o OperateLogList) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBind(&o); err != nil {
		response.ValidatorError(context, err)
		return
	}
	//  该函数主要是将本结构体的字段（成员）按照 consts.ValidatorPrefix+ json标签对应的 键 => 值 形式直接传递给下一步（控制器）
	extraAddBindDataContext := data_transfer.DataAddContext(o, consts.ValidatorPrefix, context)
	if extraAddBindDataContext == nil {
		response.ErrorSystem(context, "OperateLog 表单验证器json化失败", "")
	} else {
		// 验证完成，调用控制器,并将验证器成员(字段)递给控制器，保持上下文数据一致性
		(&auth.OperateLog{}).List(extraAddBindDataContext)
	}
}
