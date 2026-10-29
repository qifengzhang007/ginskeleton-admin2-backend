package index_wait_hand_msg_exclude_users

// 首页待办消息排除人员列表数据（关联用户表返回账号、姓名，方便前端展示）
type ExcludeUsersList struct {
	Id               int64  `json:"id"`
	FkUsersIdExclude int    `json:"fk_users_id_exclude"`
	UserName         string `json:"user_name"`
	RealName         string `json:"real_name"`
	Remark           string `json:"remark"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}
