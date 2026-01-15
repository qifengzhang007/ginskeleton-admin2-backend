package data_type

// 审批动作 - 数据类型
type ApproveActionParams struct {
	// 审批动作参数
	ApproveAction struct {
		PageCode     string `binding:"required" json:"page_code"`
		WfApproveNo  string `json:"wf_approve_no"`
		WfNodeId     string `binding:"required" json:"wf_node_id"`
		WfNodeType   string `binding:"required" json:"wf_node_type"`
		WfNodeTitle  string `binding:"required" json:"wf_node_title"`
		IsView       int    `json:"is_view"`
		WfAction     string `binding:"required" json:"wf_action"`
		ApproveIdeas string `binding:"required" json:"approve_ideas"`
	} `json:"approve_action"`
	// 后台需要执行的sql表达式
	SqlExpr []struct {
		Type            string `json:"type"`
		Action          string `json:"action"`
		IsActive        bool   `json:"isActive"`
		JsCode          string `json:"jsCode"`
		SqlCode         string `json:"sqlCode"`
		SqlCodeReplaced string `json:"sqlCodeReplaced"`
	} `json:"sql_expr"`
	// 下一个节点信息处理
	NextNodeApproveParams struct {
		WfApproveNo        string `json:"wf_approve_no"`
		WfNodeType         string `binding:"required" json:"wf_node_type"`
		WfNodeId           string `binding:"required" json:"wf_node_id"`
		WfNodeTitle        string `binding:"required" json:"wf_node_title"`
		FkWfDesignInfoId   int    `json:"fk_wf_design_info_id"`
		ApproveMethod      int    `binding:"required" json:"approve_method"`
		ApproveSetUserList []struct {
			Id       int    `json:"id"`
			UserName string `json:"user_name"`
			RealName string `json:"real_name"`
		} `json:"approve_set_user_list"`
		ApproveSetPostList []struct {
			Id    int    `json:"id"`
			Title string `json:"title"`
		} `json:"approve_set_post_list"`
		ApproveFindUserBySqlExpr         string `json:"approve_find_user_by_sql_expr"`
		ApproveFindUserBySqlExprReplaced string `json:"approve_find_user_by_sql_expr_replaced"`
		ExcludeUsers                     []struct {
			Id       int    `json:"id"`
			UserName string `json:"user_name"`
			RealName string `json:"real_name"`
		} `json:"exclude_users"`
	} `json:"next_node_approve_params"`
	CurrentWfGraphData struct {
		WfApproveNo string `json:"wf_approve_no"`
		WfGraph     string `binding:"required"  json:"wf_graph"`
	} `json:"current_wf_graph_data"`
}
