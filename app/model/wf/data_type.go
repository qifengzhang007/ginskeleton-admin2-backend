package wf

//var mux sync.Mutex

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

type WfStepItem struct {
	WfApproveStepCurrentId    int64  `json:"wf_approve_step_current_id"` // 当前审批表的id
	WfApproveNo               string `json:"wf_approve_no"`
	WfNodeType                string `json:"wf_node_type"`
	WfCurNodeId               string `json:"wf_cur_node_id"`
	WfCurNodeTitle            string `json:"wf_cur_node_title"`
	ApproveMethod             int    `json:"approve_method"`
	ApproveMethodName         string `json:"approve_method_name"`
	ApproveIdeas              string `json:"approve_ideas"`
	ApproveFinalUsers         string `json:"approve_final_users"`
	ApproveFinalUsersRealName string `json:"approve_final_users_real_name"`
	WfDesignInfoModel
}

// 审批动作操作参数  - 记录节点、连线状态操作参数
type ApproveActionParams struct {
	WfApproveNo string `json:"wf_approve_no"`
	NodeType    string `json:"node_type"`
	EleId       string `json:"ele_id"`
	Status      string `json:"status"`
	Remark      string `json:"remark"`
}

type historyApproveStep struct {
	WfNodeType        string `json:"wf_node_type"`
	NodeTitle         string `json:"node_title"`
	WfNodeId          string `json:"wf_node_id"`
	FkApproveUserId   int    `json:"fk_approve_user_id"`
	RealName          string `json:"real_name"`
	ApproveIdeas      string `json:"approve_ideas"`
	ApproveMethodName string `json:"approve_method_name"`
	ApproveAction     string `json:"approve_action"`
	ApproveActionName string `json:"approve_action_name"`
	StartDatetime     string `json:"start_datetime"`
	CreatedAt         string `json:"created_at"`
	MentionUsers      string `json:"mention_users"`
}

// 查询当前审批步骤信息
type WfCurApproveStepInfo struct {
	WfStepItem               WfStepItem            `json:"wf_step_item"`
	ApproveActionParams      []ApproveActionParams `json:"approve_action_params"`
	HistoryApproveStepDetail []historyApproveStep  `json:"history_approve_step_detail"`
}

// 节点审批人列表
type NodeJoinUsers struct {
	Id       int    `json:"id"`
	UserName string `json:"user_name"`
	RealName string `json:"real_name"`
}

// 当前步骤表与审批人关联表
type WfApproveCurrentStepJoinUser struct {
	Id                              int64 `json:"id"`
	Fid                             int64 `json:"fid"`
	WfApproveStepCurrentJoinUsersId int64 `json:"wf_approve_step_current_join_users_id"` // 参与审批当前步骤的子表id
	FkJoinUsersId                   int64 `json:"fk_join_users_id"`                      // 审批人id
	WfPriority                      int64 `json:"wf_priority"`
	Status                          int64 `json:"status"`
}

// 参与审批人
type JoinApproveUsers struct {
	RealNames      string `json:"real_names"`
	FkJoinUsersIds string `json:"fk_join_users_ids"`
}
