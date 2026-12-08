package business_rela_wf

type BaseField struct {
	Action           string  `form:"action" json:"action" binding:"required,min=1"`
	Id               float64 `form:"id" json:"id" binding:"required_if=Action update"` // 更新、审批时必填
	Title            string  `form:"title" json:"title" binding:"required,min=1"`
	Type             int     `form:"type" json:"type"  binding:"required,min=1"`
	Status           int     `form:"status" json:"status" `
	StartDatetime    string  `form:"start_datetime" json:"start_datetime" binding:"required,min=1"`
	EndDatetime      string  `form:"end_datetime" json:"end_datetime" binding:"required,min=1"`
	RequestRange     float64 `form:"request_range" json:"request_range"  binding:"required,gt=0"`
	Reason           string  `form:"reason" json:"reason" binding:"required,min=1"`
	Remark           string  `form:"remark" json:"remark"`
	FormPageCode     string  `form:"form_page_code" json:"form_page_code"`
	ApproveNo        string  `form:"approve_no" json:"approve_no"`
	ApproveCurNode   string  `form:"approve_cur_node" json:"approve_cur_node"`
	WfIsStarted      *int    `form:"wf_is_started" json:"wf_is_started"`
	WfCommitUserId   int     `form:"wf_commit_user_id" json:"wf_commit_user_id"`
	WfCommitUserInfo string  `form:"wf_commit_user_info" json:"wf_commit_user_info"`
}
