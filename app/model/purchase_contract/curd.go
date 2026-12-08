package purchase_contract

import (
	"errors"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/validator/web/purchase_contract_vali/types"
	"ginskeleton/app/model"
	"ginskeleton/app/utils/data_bind"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// 该文件提供采购合同主表(tb_purchase_contract)、明细子表(tb_purchase_contract_detail)的 CRUD 操作方法

func PurchaseContractFactory(sqlType string) *PurchaseContractModel {
	return &PurchaseContractModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

type PurchaseContractModel struct {
	model.BaseModel
	Title          string  `json:"title"`
	FkUsersIdDraft int     `json:"fk_users_id_draft"`
	Type           int     `json:"type"`
	PartACompany   string  `json:"part_a_company"`
	TotalMoney     float64 `json:"total_money"`
	Summary        string  `json:"summary"`
	FilePath       string  `json:"file_path"`
	Remark         string  `json:"remark"`
	Status         int     `json:"status"` // 状态——1=创建;2=审批中;3=被退回;4= 审批通过 ;999=流程中止
	// ↓ ↓ ↓ 下面的字段，主要是工作流审批时需要  ↓ ↓ ↓
	FormPageCode     string `json:"form_page_code"`
	ApproveNo        string `json:"approve_no"`
	ApproveCurNode   string `json:"approve_cur_node"`
	WfIsStarted      int    `json:"wf_is_started"`
	WfCommitUserId   int    `json:"wf_commit_user_id"`
	WfCommitUserInfo string `json:"wf_commit_user_info"`
}

const purchaseContractDetailTable = "tb_purchase_contract_detail"

// 主表表名
func (p *PurchaseContractModel) TableName() string {
	return "tb_purchase_contract"
}

// 根据条件查询数据量
func (p *PurchaseContractModel) getCounts(title string, contractType int) (count int64) {
	sql := `SELECT COUNT(*) AS counts FROM tb_purchase_contract WHERE title LIKE ? AND (? = -1 OR type = ?)`
	_ = p.Raw(sql, "%"+title+"%", contractType, contractType).First(&count)
	return
}

// 查询（根据条件查询数据列表）
// @ id>0 ，根据id只查询一条记录，id=0时，根据参数中设置的条件查询多条记录
func (p *PurchaseContractModel) List(id int, title string, contractType, offset, limit int) (counts int64, list []PurchaseContractList) {
	// 需要查询单条 + 多条件查询，sql查询公共部分提取出来
	sql := `
	SELECT a.id, cast(a.id as char) as form_id_uuid, a.title,a.fk_users_id_draft,
	COALESCE(NULLIF(b.real_name,''),IFNULL(b.user_name,'')) AS fk_users_id_draft_name,
	a.type,
	(case a.type when 1 then '固定资产合同' when 2 then '无形资产合同(软件类)' when 3 then '框架协议合同' else '未知' end) as type_name,
	a.part_a_company,a.total_money,a.summary,a.file_path,a.remark,
	a.status,
	(case a.status when 1 then '创建' when 2 then '审批中' when 3 then '被退回'
	when 4 then '审批完成' when 999 then '流程中止' else '未定义(未知状态)' end) as status_name,
	a.form_page_code,a.approve_no,a.approve_cur_node,a.wf_is_started,a.wf_commit_user_id,a.wf_commit_user_info,
	a.created_at,a.updated_at,
	(SELECT COUNT(*) FROM tb_purchase_contract_detail d WHERE d.fk_purchase_contract_id=a.id) as detail_counts
	FROM tb_purchase_contract a LEFT JOIN tb_users b ON a.fk_users_id_draft=b.id
	`
	// 如果id > 0, 说明是根据id查询单条记录
	if id > 0 {
		// 注意： 拼接sql条件时增加空格，避免和前半部分直接拼接，导致sql格式错误
		sql += ` WHERE a.id=?`
		if res := p.Raw(sql, id).Find(&list); res.Error == nil && res.RowsAffected > 0 {
			// 查询明细子表数据
			var detailList []PurchaseContractDetailList
			if res := p.Raw(`
				SELECT d.id,d.fk_purchase_contract_id,d.name,d.spec,d.num,d.price,d.total,d.remark
				FROM tb_purchase_contract_detail d
				WHERE d.fk_purchase_contract_id=?
				ORDER BY d.id ASC
				`, id).Find(&detailList); res.Error == nil {
				list[0].Children = detailList
			}
			return 1, list
		}
	} else {
		// 当id=0时，根据其他条件查询列表数据
		counts = p.getCounts(title, contractType)
		if counts > 0 {
			sql += `
			WHERE a.title LIKE ? AND (? = -1 OR a.type = ?)
			ORDER BY a.id DESC
			LIMIT ?,?
			`
			if res := p.Raw(sql, "%"+title+"%", contractType, contractType, offset, limit).Find(&list); res.Error == nil {
				return counts, list
			} else {
				variable.ZapLog.Error("PurchaseContractModel 查询列表出错", zap.Error(res.Error))
				return counts, nil
			}
		}
	}
	return 0, nil
}

// 新增（主表 + 明细子表，同一个事务）
func (p *PurchaseContractModel) InsertData(ctx *gin.Context) bool {
	data, isOk := ctx.MustGet(variable.PurchaseContractKeyCreate).(types.PurchaseContractCreate)
	if !isOk {
		variable.ZapLog.Error("PurchaseContractModel 获取新增参数失败")
		return false
	}

	var tmp PurchaseContractModel
	if err := data_bind.ShouldBindFormDataToModel(ctx, &tmp); err != nil {
		variable.ZapLog.Error("PurchaseContractModel 数据绑定出错", zap.Error(err))
		return false
	}
	// 流程相关字段初始值（本表单固定绑定采购合同审批流程模板）
	tmp.Status = 1
	tmp.FormPageCode = "PurchaseContractForm"

	err := p.DB.Transaction(func(tx *gorm.DB) error {
		// 1、主表数据
		if err := tx.Create(&tmp).Error; err != nil {
			return err
		}
		if tmp.Id <= 0 {
			return errors.New("主表新增失败,未获取到主键id")
		}
		// 2、明细子表数据，外键使用主表自增id
		if len(data.Children) == 0 {
			return nil
		}
		for index := range data.Children {
			data.Children[index].FkPurchaseContractId = int(tmp.Id)
		}
		return tx.Table(purchaseContractDetailTable).Omit("CreatedAt", "UpdatedAt").Create(&data.Children).Error
	})
	if err != nil {
		variable.ZapLog.Error("PurchaseContractModel 新增出错", zap.Error(err))
		return false
	}
	return true
}

// 更新（主表 + 明细子表，同一个事务）
func (p *PurchaseContractModel) UpdateData(ctx *gin.Context) (bool, int64) {
	data, isOk := ctx.MustGet(variable.PurchaseContractKeyEdit).(types.PurchaseContractEdit)
	if !isOk {
		variable.ZapLog.Error("PurchaseContractModel 获取更新参数失败")
		return false, 0
	}

	var tmp PurchaseContractModel
	if err := data_bind.ShouldBindFormDataToModel(ctx, &tmp); err != nil {
		variable.ZapLog.Error("PurchaseContractModel 数据绑定出错", zap.Error(err))
		return false, 0
	}

	err := p.DB.Transaction(func(tx *gorm.DB) error {
		// 1、主表数据
		// Omit 忽略指定字段：CreatedAt 不更新；wf_commit_user_id、wf_commit_user_info 由业务表单提交时维护；
		// 其余流程状态相关字段（status、form_page_code、approve_no、approve_cur_node、wf_is_started）
		// 仍由工作流引擎维护，业务编辑时忽略，避免被全量更新清空
		if err := tx.Omit("CreatedAt", "status", "form_page_code", "approve_no", "approve_cur_node",
			"wf_is_started").Save(&tmp).Error; err != nil {
			return err
		}
		// 2、明细子表数据
		for index := range data.Children {
			data.Children[index].FkPurchaseContractId = int(tmp.Id)
		}
		return p.subInsertEdit(tx, "update", data.Children, data.ChildrenDelIds)
	})
	if err != nil {
		variable.ZapLog.Error("PurchaseContractModel 更新出错", zap.Error(err))
		return false, 0
	}
	return true, tmp.Id
}

// 批量删除（主表 + 明细子表，同一个事务）
// @ids 表示主表ids，多个使用英文逗号分隔
func (p *PurchaseContractModel) DeleteData(ids string) bool {
	err := p.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM tb_purchase_contract WHERE FIND_IN_SET(id,?)", ids).Error; err != nil {
			return err
		}
		return tx.Exec("DELETE FROM "+purchaseContractDetailTable+" WHERE FIND_IN_SET(fk_purchase_contract_id,?)", ids).Error
	})
	if err != nil {
		variable.ZapLog.Error("PurchaseContractModel 删除出错", zap.Error(err))
		return false
	}
	return true
}

// 根据主表id查询明细子表数据
func (p *PurchaseContractModel) GetSubList(contractId int) (list []PurchaseContractDetailList, counts int64) {
	if res := p.Table(purchaseContractDetailTable).Where("fk_purchase_contract_id=?", contractId).Order("id ASC").Find(&list); res.Error != nil {
		variable.ZapLog.Error("PurchaseContractModel 查询明细子表出错", zap.Error(res.Error))
		return nil, 0
	}
	counts = int64(len(list))
	return
}

// 明细子表的新增、更新、删除处理
func (p *PurchaseContractModel) subInsertEdit(tx *gorm.DB, action string, data []types.PurchaseContractDetail, delIds string) error {
	// 修改时删除前端已移除的明细数据
	if delIds != "" {
		if err := tx.Exec("DELETE FROM "+purchaseContractDetailTable+" WHERE FIND_IN_SET(id,?)", delIds).Error; err != nil {
			return err
		}
	}
	if len(data) == 0 {
		return nil
	}
	switch action {
	case "insert":
		return tx.Table(purchaseContractDetailTable).Omit("CreatedAt", "UpdatedAt").Create(&data).Error
	case "update":
		for index := range data {
			if data[index].Id > 0 {
				if err := tx.Table(purchaseContractDetailTable).Omit("CreatedAt").Save(&data[index]).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Table(purchaseContractDetailTable).Omit("CreatedAt", "UpdatedAt").Create(&data[index]).Error; err != nil {
					return err
				}
			}
		}
	}
	return nil
}
