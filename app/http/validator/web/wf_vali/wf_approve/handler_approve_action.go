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

	// 将前端编码后的 sql 表达式还原为明文（sql_expr 中的 sqlCode / sqlCodeReplaced）
	for i := range h.ApproveActionParams.SqlExpr {
		h.ApproveActionParams.SqlExpr[i].SqlCode = sqlDecode(h.ApproveActionParams.SqlExpr[i].SqlCode)
		h.ApproveActionParams.SqlExpr[i].SqlCodeReplaced = sqlDecode(h.ApproveActionParams.SqlExpr[i].SqlCodeReplaced)
	}

	context.Set(variable.SystemWfActionParamsKey, h.ApproveActionParams)
	(&wf_ctrl.WfApproveActionCtrl{}).HandlerAction(context)

}
