package wf_approve

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/http/controller/web/wf_ctrl"
	"ginskeleton/app/http/validator/core/data_transfer"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type WfDestroy struct {
	WfApproveNo string `binding:"required" form:"wf_approve_no" json:"wf_approve_no"` // 流程审批编号
	FormIdUuid  string `binding:"required" form:"form_id_uuid" json:"form_id_uuid"`   // 业务表单的id或者uuid(唯一值)
	PageCode    string `binding:"required" form:"page_code" json:"page_code"`         // 业务表单页面编码
}

func (w WfDestroy) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBind(&w); err != nil {
		response.ValidatorError(context, err)
		return
	}

	//  该函数主要是将本结构体的字段（成员）按照 consts.ValidatorPrefix+ json标签对应的 键 => 值 形式直接传递给下一步（控制器）
	extraAddBindDataContext := data_transfer.DataAddContext(w, consts.ValidatorPrefix, context)
	if extraAddBindDataContext == nil {
		response.ErrorSystem(context, "wf_approve.WfDestroy 表单验证器json化失败", "")
	} else {
		// 验证完成，调用控制器,并将验证器成员(字段)递给控制器，保持上下文数据一致性
		(&wf_ctrl.WfApproveActionCtrl{}).WfDestroy(extraAddBindDataContext)
	}
}
