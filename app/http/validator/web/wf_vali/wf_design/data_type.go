package wf_design

type SearchField struct {
	WfNoOrName     string `form:"wf_no_or_name" json:"wf_no_or_name"`
	WfVersion      string `form:"wf_version" json:"wf_version"`
	PageNameOrCode string `form:"page_name_or_code" json:"page_name_or_code"`
}

type CreateEditField struct {
	WfNo        string `form:"wf_no" json:"wf_no" binding:"required,min=1"`
	WfName      string `form:"wf_name" json:"wf_name" binding:"required,min=1"`
	WfVersion   string `form:"wf_version" json:"wf_version" binding:"required,min=1"`
	PageName    string `form:"page_name" json:"page_name" binding:"required,min=1"`
	PageCode    string `form:"page_code" json:"page_code" binding:"required,min=1"`
	Status      int    `form:"status" json:"status"`
	Remark      string `form:"remark" json:"remark"`
	FkAddUserId int    `form:"fk_add_user_id" json:"fk_add_user_id" binding:"required,min=1"`
	// 以下是2个大字段
	WfGraph                string `form:"wf_graph" json:"wf_graph" binding:"required,min=1"`
	WfNodeSet              string `form:"wf_nodeset" json:"wf_nodeset"`
	IsUpdateExecutingWfTpl int    `form:"is_update_executing_wf_tpl"  json:"is_update_executing_wf_tpl"`
}

type Id struct {
	Id float64 `form:"id" json:"id" binding:"required,min=1"` // 注意：gin数字的存储形式以 float64 接受
}

type Ids struct {
	Ids string `form:"ids" json:"ids" binding:"required,min=1"`
}
