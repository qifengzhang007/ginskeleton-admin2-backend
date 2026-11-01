package purchase_contract_vali

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/controller/web/purchase_contract_ctrl"
	"ginskeleton/app/http/validator/core/data_transfer"
	"ginskeleton/app/http/validator/web/purchase_contract_vali/types"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type Create struct {
	types.PurchaseContractCreate
}

func (p Create) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过（主表+子表统一按照json格式提交）
	if err := context.ShouldBindJSON(&p); err != nil {
		response.ValidatorError(context, err)
		return
	}

	// 主表、子表整体数据结构存储在上下文，便于 model 层处理子表
	context.Set(variable.PurchaseContractKeyCreate, p.PurchaseContractCreate)

	//  该函数主要是将本结构体的字段（成员）按照 consts.ValidatorPrefix+ json标签对应的 键 => 值 形式直接传递给下一步（控制器）
	extraAddBindDataContext := data_transfer.DataAddContext(p, consts.ValidatorPrefix, context)
	if extraAddBindDataContext == nil {
		response.ErrorSystem(context, "PurchaseContractCreate 表单验证器json化失败", "")
	} else {
		// 验证完成，调用控制器,并将验证器成员(字段)递给控制器，保持上下文数据一致性
		(&purchase_contract_ctrl.PurchaseContractCtrl{}).Create(extraAddBindDataContext)
	}
}
