package wf_approve

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/http/controller/web/wf_ctrl"
	"ginskeleton/app/http/validator/core/data_transfer"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type GetCurStepInfo struct {
	ApproveNo    string `form:"approve_no" json:"approve_no"`
	FormPageCode string `form:"form_page_code" json:"form_page_code" binding:"required"`
}

func (g GetCurStepInfo) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBind(&g); err != nil {
		response.ValidatorError(context, err)
		return
	}

	//  该函数主要是将本结构体的字段（成员）按照 consts.ValidatorPrefix+ json标签对应的 键 => 值 形式直接传递给下一步（控制器）
	extraAddBindDataContext := data_transfer.DataAddContext(g, consts.ValidatorPrefix, context)
	if extraAddBindDataContext == nil {
		response.ErrorSystem(context, "wf_approve.GetCurStepInfo 表单验证器json化失败", "")
	} else {
		// 验证完成，调用控制器,并将验证器成员(字段)递给控制器，保持上下文数据一致性
		(&wf_ctrl.WfApproveActionCtrl{}).GetCurrentStepInfo(extraAddBindDataContext)
	}
}
