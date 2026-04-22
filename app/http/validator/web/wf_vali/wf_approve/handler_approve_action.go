package wf_approve

import (
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/controller/web/wf_ctrl"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve/data_type"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type HandlerApproveAction struct {
	data_type.ApproveActionParams
}

func (h HandlerApproveAction) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBindJSON(&h); err != nil {
		response.ValidatorError(context, err)
		return
	}

	context.Set(variable.SystemWfActionParamsKey, h.ApproveActionParams)
	(&wf_ctrl.WfApproveActionCtrl{}).HandlerAction(context)

}
