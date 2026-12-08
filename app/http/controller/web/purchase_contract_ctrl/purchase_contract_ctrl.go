package purchase_contract_ctrl

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/model/purchase_contract"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type PurchaseContractCtrl struct{}

// 采购合同主表列表
func (p *PurchaseContractCtrl) List(ctx *gin.Context) {
	var title = ctx.GetString(consts.ValidatorPrefix + "title")
	var contractType = ctx.GetFloat64(consts.ValidatorPrefix + "type")
	var limit = ctx.GetFloat64(consts.ValidatorPrefix + "limit")
	var offset = (ctx.GetFloat64(consts.ValidatorPrefix+"page") - 1) * limit

	M := purchase_contract.PurchaseContractFactory("")
	if counts, lists := M.List(0, title, int(contractType), int(offset), int(limit)); counts > 0 {
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": counts, "data": lists})
	} else {
		response.Fail(ctx, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}

// 新增（主表 + 明细子表）
func (p *PurchaseContractCtrl) Create(ctx *gin.Context) {
	M := purchase_contract.PurchaseContractFactory("")
	if M.InsertData(ctx) {
		response.Success(ctx, consts.CurdStatusOkMsg, "")
	} else {
		response.Fail(ctx, consts.CurdCreatFailCode, consts.CurdCreatFailMsg, "")
	}
}

// 更新（主表 + 明细子表）
func (p *PurchaseContractCtrl) Edit(ctx *gin.Context) {
	M := purchase_contract.PurchaseContractFactory("")
	if res, id := M.UpdateData(ctx); res {
		// 凡是需要进行流程审批的表单 model，更新接口，都必须返回主表id
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"id": id})
	} else {
		response.Fail(ctx, consts.CurdUpdateFailCode, consts.CurdUpdateFailMsg, "")
	}
}

// 批量删除（主表 + 明细子表）
func (p *PurchaseContractCtrl) Destroy(ctx *gin.Context) {
	ids := ctx.GetString(consts.ValidatorPrefix + "ids")
	M := purchase_contract.PurchaseContractFactory("")
	if M.DeleteData(ids) {
		response.Success(ctx, consts.CurdStatusOkMsg, "")
	} else {
		response.Fail(ctx, consts.CurdDeleteFailCode, consts.CurdDeleteFailMsg, "")
	}
}

// 根据主表id查询明细子表数据
func (p *PurchaseContractCtrl) ChildrenList(ctx *gin.Context) {
	var contractId = ctx.GetFloat64(consts.ValidatorPrefix + "fk_purchase_contract_id")
	M := purchase_contract.PurchaseContractFactory("")
	if lists, counts := M.GetSubList(int(contractId)); counts > 0 {
		response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": counts, "data": lists})
	} else {
		response.Fail(ctx, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}
