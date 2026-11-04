package data_type

// 下一个审批节点的参数结构
// 单目标提交(next_node_approve_params) 与 分支多目标提交(next_node_approve_params_list) 共用
type NextNodeApproveParamsItem struct {
	WfApproveNo string `json:"wf_approve_no"`
	WfNodeType  string `binding:"required" json:"wf_node_type"`
	WfNodeId    string `binding:"required" json:"wf_node_id"`
	WfNodeTitle string `binding:"required" json:"wf_node_title"`
	//MentionUserIds     string `json:"mention_user_ids"`
	FkWfDesignInfoId   int `json:"fk_wf_design_info_id"`
	ApproveMethod      int `binding:"required" json:"approve_method"`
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
}

// 审批动作 - 数据类型
type ApproveActionParams struct {
	// 审批动作参数
	ApproveAction struct {
		FormIdUuid             string `binding:"required" json:"form_id_uuid"`         // 业务表单的id或者uuid(唯一值)
		WfCommitUserId         int    `binding:"required"  json:"wf_commit_user_id"`   // 提交用户
		WfCommitUserInfo       string `binding:"required"  json:"wf_commit_user_info"` // 提交用户
		WfNo                   string `binding:"required"  json:"wf_no"`               // 工作流设计时指定的编码
		WfName                 string `binding:"required"  json:"wf_name"`
		WfVersion              string `binding:"required"  json:"wf_version"`
		PageCode               string `binding:"required" json:"page_code"`
		WfApproveNo            string `json:"wf_approve_no"` // 业务表单生成的审批流程编号
		WfApproveTitle         string `binding:"required" json:"wf_approve_title"`
		WfNodeId               string `binding:"required" json:"wf_node_id"`
		WfApproveStepCurrentId int    `json:"wf_approve_step_current_id"`
		WfNodeType             string `binding:"required" json:"wf_node_type"`
		WfNodeTitle            string `binding:"required" json:"wf_node_title"`
		IsView                 int    `json:"is_view"`
		ApproveMethod          int    `binding:"required" json:"approve_method"`
		WfAction               string `binding:"required" json:"wf_action"`
		ApproveIdeas           string `binding:"required" json:"approve_ideas"`
		AdditionUserIds        string `form:"addition_user_ids" json:"addition_user_ids"` // 流程提交 + 加签(后置) 追加的审批人
		MentionUserIds         string `json:"mention_user_ids"`                           // 抄送+知会 用户id列表，放在倩倩步骤处理，避免并审节点时，第一个人提交无法抄送+知会其他审批人
	} `json:"approve_action"`
	// 后台需要执行的sql表达式
	SqlExpr []struct {
		Type            string `json:"type"`
		Action          string `json:"action"`
		IsActive        bool   `json:"isActive"`
		JsCode          string `json:"jsCode"`
		SqlCode         string `json:"sqlCode"`
		SqlCodeReplaced string `json:"sqlCodeReplaced"`
		EleId           string `json:"eleId"` // 事件绑定的元素id（节点id 或 连接线id，连接线id以 polyline 开头）
	} `json:"sql_expr"`
	// 下一个节点信息处理
	NextNodeApproveParams NextNodeApproveParamsItem `json:"next_node_approve_params"`
	// 分支节点(custom-diverge)全量分叉时，一次提交多个目标节点；每个目标在同一流程内各创建一条进行中的当前步骤
	// 未提供该列表时，退化为单目标 NextNodeApproveParams(保持原有行为)
	NextNodeApproveParamsList []NextNodeApproveParamsItem `json:"next_node_approve_params_list"`
	CurrentWfGraphData        struct {
		WfGraph   string `binding:"required"  json:"wf_graph"`
		WfNodeSet string `binding:"required"  json:"wf_node_set"`
	} `json:"current_wf_graph_data"`

	NodeLineChangeParams []struct {
		NodeType string `json:"nodeType"`
		EleId    string `json:"eleId"`
		Status   string `json:"status"`
	} `json:"node_line_change_params"`
}

// 保存工作流 - 旧版本备份
//type WfSaveCurrentStep struct {
//	WfApproveNo  string `form:"wf_approve_no" json:"wf_approve_no"`
//	ApproveIdeas string `binding:"required"  form:"wf_approve_ideas" json:"wf_approve_ideas"`
//	WfCurNodeId  string `binding:"required"  form:"wf_node_id" json:"wf_node_id"`
//	PageCode     string `binding:"required"  form:"page_code" json:"page_code"`
//}

type WfSaveCurrentStep struct {
	WfAction         string `binding:"required,contains=wfSave" form:"wf_action" json:"wf_action"`
	WfApproveTitle   string `binding:"required" form:"wf_approve_title"   json:"wf_approve_title"`
	WfCommitUserInfo string `binding:"required"  form:"wf_commit_user_info"  json:"wf_commit_user_info"`
	WfApproveNo      string `form:"wf_approve_no"  json:"wf_approve_no"`
	WfVersion        string `binding:"required"  form:"wf_version" json:"wf_version"`
	FormIdUuid       string `binding:"required"  form:"form_id_uuid" json:"form_id_uuid"`
	WfNodeType       string `binding:"required"  form:"wf_node_type"  json:"wf_node_type"`
	WfNodeId         string `binding:"required"  form:"wf_node_id" json:"wf_node_id"`
	WfNodeTitle      string `binding:"required"   form:"wf_node_title" json:"wf_node_title"`
	ApproveMethod    int    `binding:"required"   form:"approve_method"  json:"approve_method"`
	WfCommitUserId   int    `binding:"required"   form:"wf_commit_user_id"  json:"wf_commit_user_id"`
	MentionUserIds   string `form:"mention_user_ids"   json:"mention_user_ids"`
	WfApproveIdeas   string `form:"wf_approve_ideas" json:"wf_approve_ideas"`
	WfNo             string `binding:"required" form:"wf_no"  json:"wf_no"`
	WfName           string `binding:"required"  form:"wf_name"  json:"wf_name"`
	PageCode         string `binding:"required" form:"page_code"  json:"page_code"`
	SqlCode          string `form:"sql_code" json:"sql_code"`
}

// 撤回一步
type WfRecall struct {
	BackTo                 *int   `binding:"required,oneof=0 1" form:"back_to" json:"back_to"` // 退回到 0 = 开始节点 ，1 = 撤回一步
	WfApproveStepCurrentId int    `binding:"required" form:"wf_approve_step_current_id" json:"wf_approve_step_current_id"`
	WfApproveNo            string `binding:"required" form:"wf_approve_no" json:"wf_approve_no"`
	NodeType               string `binding:"required" form:"node_type" json:"node_type"`
	ApproveIdeas           string `binding:"required_if=BackTo 0" form:"approve_ideas" json:"approve_ideas"`
	MentionUserIds         string `form:"mention_user_ids" json:"mention_user_ids"`
}

// 提交支持的加签(前置)
type AdditionApproveUser struct {
	WfApproveStepCurrentId int    `binding:"required" form:"wf_approve_step_current_id" json:"wf_approve_step_current_id"`
	WfApproveNo            string `binding:"required" form:"wf_approve_no" json:"wf_approve_no"`
	AdditionUserIds        string `form:"addition_user_ids" json:"addition_user_ids"`
	ApproveIdeas           string `form:"wf_approve_ideas" json:"wf_approve_ideas"`
	SqlCode                string `form:"sql_code"  json:"sql_code"`
}

type WfNotify struct {
	WfApproveNo            string  `binding:"required" form:"wf_approve_no" json:"wf_approve_no"`
	WfApproveStepCurrentId float64 `binding:"required" form:"wf_approve_step_current_id" json:"wf_approve_step_current_id"`
	WfNodeId               string  `binding:"required" form:"wf_node_id" json:"wf_node_id"`
	MentionUserIds         string  `binding:"required" form:"mention_user_ids" json:"mention_user_ids"`
}

// 流程干预确认 - json整体提交参数(参考 ApproveActionParams 的整体提交方式)
type InterventionParams struct {
	TargetStepId          int               `binding:"required" json:"target_step_id"`              // 跳转到的目标审批步骤ID
	ApproveMethod         int               `binding:"required,min=1,max=4" json:"approve_method"`  // 干预后重新指定的审批方式：1-单人单审，2-多人单审，3-多人并审，4-多人串审
	IsDeleteHistory       int               `binding:"required,oneof=0 1" json:"is_delete_history"` //是否删除历史步骤信息
	JoinApproveFinalUsers []WfStepJoinUsers `binding:"required" json:"join_approve_users_id"`       // 干预后重新指定的审批人列表，每项包含审批人id与审批状态
}

// 流程干预 - 重新指定的审批人项(审批人id+审批状态)
type WfStepJoinUsers struct {
	UserId int `binding:"required,min=1" form:"user_id" json:"user_id"`
	Status int `binding:"omitempty,oneof=0 1" form:"status" json:"status"` // 0=未审核，1=已审核
}
