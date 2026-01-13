package wf

//type WfDesignInfoList struct {
//	Id        int64  `gorm:"primaryKey" json:"id"`
//	WfNo        string `json:"wf_no"`
//	WfName      string `json:"wf_name"`
//	WfVersion   string `json:"wf_version"`
//	PageName    string `json:"page_name"`
//	PageCode    string `json:"page_code"`
//	Remark      string `json:"remark"`
//	FkAddUserId int    `json:"fk_add_user_id"`
//	WfGraph     string `json:"wf_graph"`
//	WfNodeSet   string `json:"wf_nodeset"`
//}

type WfDesignInfoList struct {
	Id            int64  `json:"id"`
	WfNo          string `json:"wf_no"`
	WfName        string `json:"wf_name"`
	WfVersion     string `json:"wf_version"`
	PageName      string `json:"page_name"`
	PageCode      string `json:"page_code"`
	Status        int    `json:"status"`
	Remark        string `json:"remark"`
	FkAddUserId   int    `json:"fk_add_user_id"`
	FkAddUserName string `json:"fk_add_user_name"`
	CreatedAt     string `json:"created_at"` // 时间日期直接按照字符串处理即可
	UpdatedAt     string `json:"updated_at"`
}
