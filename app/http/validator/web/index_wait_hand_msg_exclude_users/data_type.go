package index_wait_hand_msg_exclude_users

type UserName struct {
	UserName string `form:"user_name" json:"user_name"`
}

type BaseField struct {
	FkUsersIdExclude *float64 `form:"fk_users_id_exclude" json:"fk_users_id_exclude" binding:"required,min=1"`
	Remark           string   `form:"remark" json:"remark"`
}
