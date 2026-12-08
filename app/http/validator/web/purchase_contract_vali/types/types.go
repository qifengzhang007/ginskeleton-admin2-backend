package types

import "ginskeleton/app/http/validator/web/auth/common_data_type"

// 采购合同列表请求参数
type PurchaseContractSelect struct {
	Title string `form:"title" json:"title"`
	Type  int    `form:"type" json:"type" binding:"required"`
	common_data_type.Page
}

// 采购合同主表 + 明细子表新增参数
type PurchaseContractCreate struct {
	Action           string                   `form:"action" json:"action" binding:"required,min=1"`
	Id               float64                  `form:"id" json:"id" binding:"required_if=Action update"` // 更新、审批时必填
	Title            string                   `form:"title" json:"title" binding:"required,min=1,max=255"`
	FkUsersIdDraft   int                      `form:"fk_users_id_draft" json:"fk_users_id_draft" binding:"required,min=1"`
	Type             int                      `form:"type" json:"type" binding:"required"`
	PartACompany     string                   `form:"part_a_company" json:"part_a_company" binding:"required,min=1,max=255"`
	TotalMoney       float64                  `form:"total_money" json:"total_money" binding:"min=0"`
	Summary          string                   `form:"summary" json:"summary" binding:"max=255"`
	FilePath         string                   `form:"file_path" json:"file_path" binding:"max=255"`
	Remark           string                   `form:"remark" json:"remark" binding:"max=255"`
	WfCommitUserId   int                      `form:"wf_commit_user_id" json:"wf_commit_user_id"`
	WfCommitUserInfo string                   `form:"wf_commit_user_info" json:"wf_commit_user_info"`
	Children         []PurchaseContractDetail `json:"children" binding:"dive"`
	ChildrenDelIds   string                   `json:"children_deleted_ids"` // 修改时被前端移除的明细id列表，英文逗号分隔
}

// 采购合同主表 + 明细子表更新参数
type PurchaseContractEdit struct {
	PurchaseContractCreate
}

// 采购合同明细子表
type PurchaseContractDetail struct {
	Id                   int64   `form:"id" json:"id"`
	FkPurchaseContractId int     `form:"fk_purchase_contract_id" json:"fk_purchase_contract_id"`
	Name                 string  `form:"name" json:"name" binding:"required,min=1,max=255"`
	Spec                 string  `form:"spec" json:"spec" binding:"max=64"`
	Num                  int     `form:"num" json:"num" binding:"required,min=1"`
	Price                float64 `form:"price" json:"price" binding:"min=0"`
	Total                float64 `form:"total" json:"total" binding:"min=0"`
	Remark               string  `form:"remark" json:"remark" binding:"max=255"`
	CreatedAt            string  `json:"created_at"`
	UpdatedAt            string  `json:"updated_at"`
}
