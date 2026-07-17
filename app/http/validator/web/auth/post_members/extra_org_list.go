package post_members

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/http/controller/web/auth"
	"ginskeleton/app/http/validator/core/data_transfer"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type ExtraOrgList struct {
	FkAuthOrganizationPostId int `form:"fk_auth_organization_post_id" json:"fk_auth_organization_post_id" binding:"required"`
}

// 验证器语法，参见 Register.go文件，有详细说明
func (l ExtraOrgList) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBind(&l); err != nil {
		response.ValidatorError(context, err)
		return
	}

	//  该函数主要是将本结构体的字段（成员）按照 consts.ValidatorPrefix+ json标签对应的 键 => 值 形式直接传递给下一步（控制器）
	extraAddBindDataContext := data_transfer.DataAddContext(l, consts.ValidatorPrefix, context)
	if extraAddBindDataContext == nil {
		response.ErrorSystem(context, "ExtraOrgList 表单验证器json化失败", "")
	} else {
		// 验证完成，调用控制器,并将验证器成员(字段)递给控制器，保持上下文数据一致性
		(&auth.PostMembersController{}).ExtraOrgList(extraAddBindDataContext)
	}
}
