package business_rela_wf

type LeaveRequestModelList struct {
	LeaveRequestModel
	TypeName   string `json:"type_name"`
	StatusName string `json:"status_name"`
	// 给id起个别名，流程追踪必须的字段
	FormIdUuid string `json:"form_id_uuid"`
}
