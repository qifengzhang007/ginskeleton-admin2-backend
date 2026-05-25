package business_rela_wf

type LeaveRequestModelList struct {
	LeaveRequestModel
	TypeName   string `json:"type_name"`
	StatusName string `json:"status_name"`
}
