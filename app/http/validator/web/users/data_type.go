package users

type BaseField struct {
	UserName                 string `form:"user_name" json:"user_name" binding:"required,min=4"`
	Pass                     string `form:"pass" json:"pass" binding:"required,min=6"`
	RealName                 string `form:"real_name" json:"real_name" binding:"required,min=2"`
	Avatar                   string `form:"avatar" json:"avatar"`
	Phone                    string `form:"phone" json:"phone"`
	Status                   *int   `form:"status" json:"status" binding:"required,min=0"`
	WfPriority               int    `form:"wf_priority" json:"wf_priority" binding:"required,min=0"`
	WfPreProxyUserId         int    `form:"wf_pre_proxy_user_id" json:"wf_pre_proxy_user_id"`
	WfProxyUserId            int    `form:"wf_proxy_user_id" json:"wf_proxy_user_id"`
	FrAuthOrganizationPostId int    `form:"fr_auth_organization_post_id" json:"fr_auth_organization_post_id"`
	Remark                   string `form:"remark" json:"remark"`
}

type Id struct {
	Id float64 `form:"id" json:"id" binding:"required,min=1"`
}

type MenuId struct {
	MenuId float64 `form:"menu_id" json:"menu_id" binding:"required,min=1"`
}

type UserName struct {
	UserName string `form:"user_name" json:"user_name"`
}

type Pass struct {
	Pass string `form:"pass" json:"pass" binding:"required,min=6,max=20"` //  密码为 必填，长度>=6
}
