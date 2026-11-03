package purchase_contract

// 采购合同主表列表数据结构（包含枚举值中文名称、起草人姓名、明细数量）
type PurchaseContractList struct {
	PurchaseContractModel
	FkUsersIdDraftName string `json:"fk_users_id_draft_name"`
	TypeName           string `json:"type_name"`
	StatusName         string `json:"status_name"`
	DetailCounts       int64  `json:"detail_counts"`
	// 给id起个别名，流程追踪必须的字段
	FormIdUuid string                       `json:"form_id_uuid"`
	Children   []PurchaseContractDetailList `gorm:"-" json:"children"`
}

// 采购合同明细子表数据结构
type PurchaseContractDetailList struct {
	Id                   int64   `json:"id"`
	FkPurchaseContractId int64   `json:"fk_purchase_contract_id"`
	Name                 string  `json:"name"`
	Spec                 string  `json:"spec"`
	Num                  int     `json:"num"`
	Price                float64 `json:"price"`
	Total                float64 `json:"total"`
	Remark               string  `json:"remark"`
	CreatedAt            string  `json:"created_at"`
	UpdatedAt            string  `json:"updated_at"`
}
