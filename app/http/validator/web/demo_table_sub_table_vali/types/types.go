package types

import "ginskeleton/app/http/validator/web/auth/common_data_type"

type EmployeeLevelSelect struct {
	OrgPostId         int    `binding:"required" form:"org_post_id" json:"org_post_id"`
	EmployeeLevelName string `form:"name" json:"name"`
	common_data_type.Page
}

type EmployeeLevelCreate struct {
	FkAuthOrganizationPostId int              `binding:"required" form:"fk_auth_organization_post_id" json:"fk_auth_organization_post_id"`
	UsedType                 int              `binding:"required" form:"used_type" json:"used_type"`
	EmployeeLevelName        string           `binding:"required" form:"name" json:"name"`
	Period                   int              `binding:"required" form:"period" json:"period"`
	PeriodStartMonth         int              `binding:"required" form:"period_start_month" json:"period_start_month"`
	PeriodStartNo            int              `binding:"required" form:"period_start_no" json:"period_start_no"`
	Prority                  int              `form:"prority" json:"prority"`
	IsJoinKpi                int              `form:"is_join_kpi" json:"is_join_kpi"`
	MinScore                 *float64         `binding:"required,min=0" form:"min_score" json:"min_score"`
	MaxScore                 float64          `binding:"required,max=100" form:"max_score" json:"max_score"`
	Remark                   string           `form:"remark" json:"remark"`
	Children                 []ScoreDistrCtrl `json:"children"`
	ChildrenDelIds           string           `json:"children_deleted_ids"` // 修改时存在删除的子表id列表
}

type EmployeeLevelEdit struct {
	common_data_type.Id
	EmployeeLevelCreate
}

// 职级表子表——该职级下的绩效分数分布与控制
type ScoreDistrCtrl struct {
	common_data_type.Id
	FkEmployeeLevelId int      `binding:"required" form:"fk_employee_level_id" json:"fk_employee_level_id"`
	MinScore          *float64 `binding:"required,min=0" form:"min_score" json:"min_score"`
	MaxScore          float64  `binding:"required,max=100" form:"max_score" json:"max_score"`
	RankName          string   `binding:"required" form:"rank_name" json:"rank_name"`
	FixNum            int      `binding:"required" form:"fix_num" json:"fix_num"`
	Remark            string   `form:"remark" json:"remark"`
}
