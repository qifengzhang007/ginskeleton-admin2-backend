package wf

import "ginskeleton/app/model"

// 流程统一管理
func CreateWfManageModelFactory(sqlType string) *WfManageModel {
	return &WfManageModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

type WfManageModel struct {
	model.BaseModel
	WfTitle           string `json:"wf_title"`
	WfSubTitle        string `json:"wf_sub_title"`
	PageCode          string `json:"page_code"`
	WfVersion         string `json:"wf_version"`
	WfName            string `json:"wf_name"`
	WfApproveNo       string `json:"wf_approve_no"`
	FormIdUuid        string `json:"form_id_uuid"`
	WfNodeType        string `json:"wf_node_type"`
	WfCurNodeTitle    string `json:"wf_cur_node_title"`
	ApproveMethod     string `json:"approve_method"`
	Status            int    `json:"status"`
	WfHandlerFlag     string `json:"wf_handler_flag"`
	WfHandlerFlagName string `json:"wf_handler_flag_name"`
}

func (w *WfManageModel) List(curUserId int64, title, wfNo, tags string, offset int, limit int) (counts int64, list []WfManageModel) {
	sql := ` call  pro_wf_manage_list(?,?,?,?,?,?,@counts) `

	_ = w.Raw(sql, curUserId, title, wfNo, tags, offset, limit).Find(&list)
	_ = w.Raw("select  ifnull(@counts,0)  as   counts").First(&counts)

	return
}
