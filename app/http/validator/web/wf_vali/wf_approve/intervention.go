package wf_approve

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/controller/web/wf_ctrl"
	"ginskeleton/app/http/validator/core/data_transfer"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

// 1.流程干预 - 根据流程审批编号查询该流程可以被干预的所有审批节点(GET)
type GetWfApproveStepsByApproveNo struct {
	ApproveNo string `form:"approve_no" json:"approve_no" binding:"required"`
}

func (g GetWfApproveStepsByApproveNo) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBind(&g); err != nil {
		response.ValidatorError(context, err)
		return
	}

	//  该函数主要是将本结构体的字段（成员）按照 consts.ValidatorPrefix+ json标签对应的 键 => 值 形式直接传递给下一步（控制器）
	extraAddBindDataContext := data_transfer.DataAddContext(g, consts.ValidatorPrefix, context)
	if extraAddBindDataContext == nil {
		response.ErrorSystem(context, "wf_approve.GetWfApproveStepsByApproveNo 表单验证器json化失败", "")
	} else {
		// 验证完成，调用控制器,并将验证器成员(字段)递给控制器，保持上下文数据一致性
		(&wf_ctrl.WfApproveActionCtrl{}).GetWfApproveStepsByApproveNo(extraAddBindDataContext)
	}
}

// 2.流程干预 - 根据前端选中步骤的id查询该步骤的审批人信息(GET)
type GetCurrentStepJoinUsers struct {
	WfApproveStepCurrentId int `form:"wf_approve_step_current_id" json:"wf_approve_step_current_id" binding:"required,min=1"`
}

func (g GetCurrentStepJoinUsers) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBind(&g); err != nil {
		response.ValidatorError(context, err)
		return
	}

	extraAddBindDataContext := data_transfer.DataAddContext(g, consts.ValidatorPrefix, context)
	if extraAddBindDataContext == nil {
		response.ErrorSystem(context, "wf_approve.GetCurrentStepJoinUsers 表单验证器json化失败", "")
	} else {
		(&wf_ctrl.WfApproveActionCtrl{}).GetCurrentStepJoinUsers(extraAddBindDataContext)
	}
}

// 3.流程干预 - 干预确认(POST，参数使用json方式一次性提交，参考 HandlerApproveAction 的整体提交方式)
type Intervention struct {
	data_type.InterventionParams
}

func (h Intervention) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBindJSON(&h); err != nil {
		response.ValidatorError(context, err)
		return
	}

	context.Set(variable.SystemWfInterventionParamsKey, h.InterventionParams)
	(&wf_ctrl.WfApproveActionCtrl{}).Intervention(context)
}
