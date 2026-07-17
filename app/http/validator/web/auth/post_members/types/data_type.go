package types

type Create struct {
	OrgPostId       float64    `form:"org_post_id" json:"org_post_id" binding:"required,min=1"`
	UserId          float64    `form:"user_id" json:"user_id" binding:"required,min=1"`
	Status          *float64   `form:"status" json:"status" binding:"required,min=0"`
	Remark          string     `form:"remark" json:"remark"`
	IsSystemManage  int        `form:"is_system_manage"  json:"is_system_manage"  binding:"oneof= 1 0"`
	DelExtraOrgIds  string     `json:"del_extra_org_ids"`
	HasExtraOrgList []Children `json:"children"`
}

type Edit struct {
	Id int `json:"id"`
	Create
}

// 岗位子表 - 管理的其他节点
type Children struct {
	Id                        int    `gorm:"primaryKey" json:"id"`
	FkAuthOrganizationPostId  int    `json:"fk_auth_organization_post_id"`
	HasAuthOrganizationPostId int    `json:"has_auth_organization_post_id"`
	Status                    int    `json:"status"`
	Remark                    string `json:"remark"`
}
