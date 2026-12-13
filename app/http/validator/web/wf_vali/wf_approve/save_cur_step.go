package wf_approve

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/http/controller/web/wf_ctrl"
	"ginskeleton/app/http/validator/core/data_transfer"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type WfSaveCurrentStep struct {
	data_type.WfSaveCurrentStep
}

func (w WfSaveCurrentStep) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBind(&w); err != nil {
		response.ValidatorError(context, err)
		return
	}
	// 将可能涉及到的sql表达式还原出明文
	// fmt.Println("加密sql：",w.WfSaveCurrentStep.SqlCode)
	w.WfSaveCurrentStep.SqlCode = sqlDecode(w.WfSaveCurrentStep.SqlCode)
	// fmt.Println("解密sql：",w.WfSaveCurrentStep.SqlCode)

	//  该函数主要是将本结构体的字段（成员）按照 consts.ValidatorPrefix+ json标签对应的 键 => 值 形式直接传递给下一步（控制器）
	extraAddBindDataContext := data_transfer.DataAddContext(w, consts.ValidatorPrefix, context)
	if extraAddBindDataContext == nil {
		response.ErrorSystem(context, "wf_approve.WfSaveCurrentStep 表单验证器json化失败", "")
	} else {
		// 验证完成，调用控制器,并将验证器成员(字段)递给控制器，保持上下文数据一致性
		(&wf_ctrl.WfApproveActionCtrl{}).SaveCurStep(extraAddBindDataContext)
	}

}
