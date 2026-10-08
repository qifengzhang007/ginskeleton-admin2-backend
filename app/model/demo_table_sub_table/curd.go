package demo_table_sub_table

import (
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/validator/web/demo_table_sub_table_vali/types"
	"ginskeleton/app/model"
	"ginskeleton/app/utils/data_bind"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func EmployeeLevelFactory(sqlType string) *EmployeeLevel {
	return &EmployeeLevel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

type EmployeeLevel struct {
	model.BaseModel
	FkAuthOrganizationPostId int     `json:"fk_auth_organization_post_id"`
	UsedType                 int     `json:"used_type"`
	Name                     string  `json:"name"`
	Period                   int     `json:"period"`
	PeriodStartMonth         int     `json:"period_start_month"`
	PeriodStartNo            int     `json:"period_start_no"`
	Prority                  int     `json:"prority"`
	IsJoinKpi                int     `json:"is_join_kpi"`
	MinScore                 float64 `json:"min_score"`
	MaxScore                 float64 `json:"max_score"`
	Status                   int     `json:"status"`
	Remark                   string  `json:"remark"`
}

// 表名
func (e *EmployeeLevel) TableName() string {
	return "tb_kpi_employee_level"
}

// 根据条件查询数据量
func (e *EmployeeLevel) getCounts(orgPostId int, employeeNameLevel string) (count int64) {
	sql := `
	SELECT 
	count(*) as counts
	from  tb_kpi_employee_level  a left  join tb_auth_organization_post  b  on a.fk_auth_organization_post_id=b.id
	WHERE
	a.name like ?
	AND 
	( b.id=? or  ?=-1 )
	`
	_ = e.Raw(sql, "%"+employeeNameLevel+"%", orgPostId, orgPostId).First(&count)
	return
}

// 根据条件查询数据列表
func (e *EmployeeLevel) List(orgPostId int, employeeNameLevel string, offset, limit int) (list []EmployeeLevelList, counts int64) {
	counts = e.getCounts(orgPostId, employeeNameLevel)
	if counts > 0 {
		sql := `
		SELECT 
		a.id,a.used_type,(case a.used_type when 1 then '员工'  when 2 then '二级团队'  else  '未知' end) as used_type_name,
		a.fk_auth_organization_post_id,b.title as  fk_auth_organization_post_name,a.name,a.period,
		(case a.period when 1 then '月度'  when 2 then '季度' when 3 then '半年度' when 4 then  '年度'  else  '未知' end) as period_name,
		a.period_start_month,a.period_start_no,a.prority,
		a.is_join_kpi,(case a.is_join_kpi when 1 then  '是'  else '否(仅参与评分)' end) as is_join_kpi_name,
		a.min_score,a.max_score,a.status,(case a.status when 1 then '正常'  else '停用' end) as status_name,a.remark,a.created_at,a.updated_at
		from  tb_kpi_employee_level  a left  join tb_auth_organization_post  b  on a.fk_auth_organization_post_id=b.id
		WHERE
		a.name like ?
		AND 
		( b.id=? or  ?=-1 )
		order by  a.prority  desc
		limit ?,?
		`
		_ = e.Raw(sql, "%"+employeeNameLevel+"%", orgPostId, orgPostId, offset, limit).Find(&list)
	}

	return
}

// 新增
func (e *EmployeeLevel) InsertData(ctx *gin.Context) bool {
	if data, isOk := ctx.MustGet(variable.EmployeeLevelKeyCreate).(types.EmployeeLevelCreate); isOk {
		// 1、先处理主表数据
		var tmp EmployeeLevel
		err := data_bind.ShouldBindFormDataToModel(ctx, &tmp)
		if err != nil {
			variable.ZapLog.Error("新增绩效等级失败", zap.Error(err))
			return false
		}
		if e.Create(&tmp).Error != nil {
			return false
		}
		// 获取主表id
		variable.ZapLog.Info("新增职级基本数据新增成功", zap.Any("item", tmp))
		if tmp.Id > 0 {
			// 将主表id赋值给子表的外键
			for index, _ := range data.Children {
				data.Children[index].FkEmployeeLevelId = int(tmp.Id)
			}
			// 2、处理子表数据
			e.subInsertEdit("insert", data.Children, data.ChildrenDelIds)
		}
	}

	return true
}

// 更新
func (e *EmployeeLevel) UpdateData(ctx *gin.Context) bool {
	if data, isOk := ctx.MustGet(variable.EmployeeLevelKeyEdit).(types.EmployeeLevelEdit); isOk {
		var tmp EmployeeLevel
		err := data_bind.ShouldBindFormDataToModel(ctx, &tmp)
		if err != nil {
			variable.ZapLog.Error("更新职级基本数据失败", zap.Error(err))
			return false
		}
		// fmt.Printf("当前行数据：%+v\n", tmp)
		if e.Omit("CreatedAt").Save(&tmp).Error != nil {
			return false
		}
		// 将主表id赋值给子表的外键
		for index, _ := range data.Children {
			data.Children[index].FkEmployeeLevelId = int(tmp.Id)
		}
		// 2、处理子表数据
		e.subInsertEdit("update", data.Children, data.ChildrenDelIds)

	}

	return true
}

// 批量删除
// @ids 表示主表ids
func (e *EmployeeLevel) DeleteData(ids string) bool {
	if e.Where("FIND_IN_SET(id,?)", ids).Delete(e).Error == nil {
		// 同步删除子表
		e.Table("tb_kpi_employee_score_rank_ctrl").Where(" FIND_IN_SET(fk_employee_level_id,?)", ids).Delete(e)
		return true
	}
	return false
}

// 当前表的几个子表
// 子表1—— 分数分布控制表 tb_kpi_employee_score_rank_ctrl
// 根据主表id查询查询对应的子表明细
// @id 表示主表id(tb_kpi_employee_level)
func (e *EmployeeLevel) ListForScoreDistrCtrl(id int) (list []EmployeeScoreRankCtrl, counts int64) {
	e.Table("tb_kpi_employee_score_rank_ctrl").Where("fk_employee_level_id=?", id).Find(&list)
	counts = int64(len(list))
	return
}

// 主表一条记录(一个职级记录对应多个分数区间与分布控制逻辑)
func (e *EmployeeLevel) subInsertEdit(action string, data []types.ScoreDistrCtrl, delIds string) {
	// 修改时可能存在已有记录被删除的情况，需要删除已删除的记录
	if delIds != "" {
		e.Table("tb_kpi_employee_score_rank_ctrl").Where("FIND_IN_SET(id,?)", delIds).Delete(e)
	}
	if len(data) == 0 {
		return
	}
	switch action {
	case "insert":
		e.Table("tb_kpi_employee_score_rank_ctrl").Create(&data)
	case "update":
		e.Table("tb_kpi_employee_score_rank_ctrl").Omit("CreatedAt").Save(&data)
	}

}
