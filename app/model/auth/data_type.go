package auth

//菜单分配文件相关的数据类型

// 待分配系统的菜单、model、按钮返回结构体
type AuthSystemMenuButton struct {
	AutoKey            int
	SystemMenuFid      int
	SystemMenuButtonId int
	FrAuthSystemMenuId int
	Title              string
	NodeType           string
	ButtonId           int
	ButtonName         string
	Expand             int8
}

// // 批量写入时单条 sql 的最大行数，避免 sql 过长、prepared statement 缓存膨胀
// const batchInsertChunkSize = 100

// // 批量删除时单条 sql 的最大 id 数
// const batchDeleteChunkSize = 200

// AssignedSystemMenuButton 已分配系统给部门、岗位的的菜单、按钮返回结构体
type AssignedSystemMenuButton struct {
	AutoKey                int
	SystemMenuButtonId     int
	SystemMenuFid          int
	Title                  string
	NodeType               string
	Expand                 int8
	OrgPostId              int
	AuthPostMountHasMenuId int
	sort1                  int
	sort2                  int
}

// 根据用户id查询已经分配的权限树形结构
type OrgTree struct {
	Id       int       ` json:"id" primaryKey:"yes"`
	OrgTitle string    `json:"title"`
	OrgFid   int       `json:"org_fid" fid:"Id"`
	NodeType string    `json:"node_type"`
	Expand   bool      `json:"expand"`
	Children []OrgTree `gorm:"-" json:"children"`
}

// 组织机构数据结构

type AuthOrganizationPostTree struct {
	Id       int                        `json:"id" primaryKey:"yes"`
	Fid      int                        `json:"fid" fid:"Id"`
	Title    string                     `json:"title"`
	Status   string                     `json:"status"`
	PathInfo string                     `json:"path_info"`
	Remark   string                     `json:"remark"`
	IsLeaf   bool                       `json:"is_leaf"` // 是否为叶子节点
	Children []AuthOrganizationPostTree `gorm:"-" json:"children"`
}

// 根据ids查询数据列表
type AllAuth struct {
	Id    int    `json:"id"`
	Title string `json:"string"`
	Fid   int    `json:"fid"`
}

// 定义不同的查询结果返回的数据结构体
type MemberList struct {
	Id             int    `json:"id"`
	OrgPostId      int    `json:"org_post_id"`
	UserId         int    `json:"user_id"`
	UserName       string `json:"user_name"`
	RealName       string `json:"real_name"`
	IsSystemManage int    `json:"is_system_manage"`
	Status         int    `json:"status"`
	PostName       string `json:"post_name"`
	Remark         string `json:"remark"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

// 查询显示的菜单列表，结合了待分配的按钮作为子级数据显示
type AuthSystemMenuButtonList struct {
	Id                 int
	Fid                int
	Icon               string
	Title              string
	Name               string
	Loading            bool
	Path               string
	Component          string
	Status             int
	NodeLevel          int
	IsOutPage          int
	Sort               int
	Remark             string
	FrAuthSystemMenuId int
	ButtonId           int
	ButtonName         string
	ButtonColor        string
}

// 系统菜单以及待分配的按钮树形化结构体
type AuthSystemMenuButtonListTree struct {
	Id        int    `json:"id" primaryKey:"yes"`
	Fid       int    `json:"fid"`
	Icon      string `json:"icon"`
	Title     string `json:"title"`
	Name      string `json:"name"`
	Loading   bool   `json:"loading"`
	Path      string `json:"path"`
	Component string `json:"component"`
	Status    int    `json:"status"`
	IsOutPage int    `json:"is_out_page"`
	NodeLevel int    `json:"node_level"`
	Sort      int    `json:"sort"`
	Remark    string `json:"remark"`
	Children  []struct {
		FrAuthSystemMenuId int    `fid:"Id" json:"fr_auth_system_menu_id" `
		ButtonId           int    `json:"button_id" primaryKey:"yes"`
		ButtonName         string `json:"button_name"`
		ButtonColor        string `json:"button_color"`
	} `json:"button_list" gorm:"-"`
}

// 接口返回数据类型结构体（左侧菜单树）
type AuthSystemMenuTree struct {
	Id         int                  `json:"id" primaryKey:"yes" `
	Fid        int                  `json:"fid" fid:"Id"`
	Title      string               `json:"title"`
	Name       string               `json:"name"`
	Icon       string               `gorm:"icon" json:"icon"`
	Path       string               `gorm:"path" json:"path"`
	NodeLevel  int                  `json:"node_level"`
	Component  string               `json:"component"`
	IsOutPage  int                  `json:"is_out_page"`
	HasSubNode int                  `json:"has_sub_node"`
	IsLeaf     bool                 `json:"is_leaf"`
	Children   []AuthSystemMenuTree `gorm:"-" json:"children"`
}

// 系统菜单挂接的按钮列表
type SystemMenuButtonList struct {
	Id                 int    `json:"id"`
	FrAuthSystemMenuId int    `json:"fr_auth_system_menu_id"`
	FrAuthButtonCnEnId int    `json:"fr_auth_button_cn_en_id"`
	ButtonName         string `json:"button_name"`
	ButtonAliasName    string `json:"button_alias_name"`
	RequestUrl         string `json:"request_url"`
	RequestMethod      string `json:"request_method"`
	Status             int    `json:"status"`
	Remark             string `json:"remark"`
}

// 多层级树形列表，子级可能需要使用的临时常量
// 说明：前端菜单树为了区分菜单id与按钮id，对按钮id统一增加该偏移量；后端收到后按该值反向还原真实按钮id。
const TmpVal = 100000

// 批量分配权限时使用的行数据结构（仅服务端内部使用）

// OrgMenuRow 组织节点与系统菜单的挂接关系
type OrgMenuRow struct {
	OrgId  int
	MenuId int
}

// MountButtonRow 待写入的按钮权限行
type MountButtonRow struct {
	MountMenuId int
	ButtonId    int
	Alias       string
}

// MountButtonKey 按钮挂接关系的唯一键
type MountButtonKey struct {
	MountMenuId int
	ButtonId    int
}

// CasbinPolicyRow casbin p 策略行
type CasbinPolicyRow struct {
	OrgId    int
	Url      string
	Method   string
	ButtonId int
}

// CasbinGroupRow casbin g 角色继承行（子节点->父节点）
type CasbinGroupRow struct {
	ChildId  int
	ParentId int
}

// MenuPathRow 系统菜单的层级路径信息
type MenuPathRow struct {
	Id       int    `gorm:"column:id"`
	Fid      int    `gorm:"column:fid"`
	PathInfo string `gorm:"column:path_info"`
}

// MountMenuRow 已分配的菜单挂接行
type MountMenuRow struct {
	Id                      int `gorm:"column:id"`
	FrAuthOrgnizationPostId int `gorm:"column:fr_auth_orgnization_post_id"`
	FrAuthSystemMenuId      int `gorm:"column:fr_auth_system_menu_id"`
}

// MountButtonRowQuery 已分配的按钮挂接行
type MountButtonRowQuery struct {
	Id                       int `gorm:"column:id"`
	FrAuthPostMountHasMenuId int `gorm:"column:fr_auth_post_mount_has_menu_id"`
	FrAuthButtonCnEnId       int `gorm:"column:fr_auth_button_cn_en_id"`
}

// ButtonApiRow 菜单按钮对应的接口信息
type ButtonApiRow struct {
	FrAuthSystemMenuId int    `gorm:"column:fr_auth_system_menu_id"`
	FrAuthButtonCnEnId int    `gorm:"column:fr_auth_button_cn_en_id"`
	RequestUrl         string `gorm:"column:request_url"`
	RequestMethod      string `gorm:"column:request_method"`
}

// OrgPathRow 组织机构的层级路径信息
type OrgPathRow struct {
	Id       int    `gorm:"column:id"`
	PathInfo string `gorm:"column:path_info"`
}

// 岗位扩展的数据权限节点
type ExtraOrgList struct {
	Id                          int    `json:"id"`
	FkAuthOrganizationPostId    int    `json:"fk_auth_organization_post_id"`
	FkAuthOrganizationPostName  string `json:"fk_auth_organization_post_name"`
	HasAuthOrganizationPostId   int    `json:"has_auth_organization_post_id"`
	HasAuthOrganizationPostName string `json:"has_auth_organization_post_name"`
	Status                      int    `json:"status"`
	Remark                      string `json:"remark"`
}
