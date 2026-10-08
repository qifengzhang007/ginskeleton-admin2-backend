package demo_table_sub_table

type EmployeeLevelList struct {
	EmployeeLevel
	UsedTypeName               string `json:"used_type_name"`
	FkAuthOrganizationPostName string `json:"fk_auth_organization_post_name"`
	PeriodName                 string `json:"period_name"`
	IsJoinKpiName              string `json:"is_join_kpi_name"`
	StatusName                 string `json:"status_name"`
}

// 员工职级的子表1——员工绩效等级排名控制， 主表 - 子表是一对多关系
type EmployeeScoreRankCtrl struct {
	Id                int     `json:"id"`
	FkEmployeeLevelId int     `json:"fk_employee_level_id"`
	MinScore          float64 `json:"min_score"`
	MaxScore          float64 `json:"max_score"`
	RankName          string  `json:"rank_name"`
	FixNum            int     `json:"fix_num"`
	Remark            string  `json:"remark"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
}
