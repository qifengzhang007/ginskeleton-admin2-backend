package wf

// 流程保存-数据类型
type WfSaveCurrentStep struct {
	WfAction         string `form:"wf_action" json:"wf_action"`
	WfApproveTitle   string `form:"wf_approve_title" json:"wf_approve_title"`
	WfCommitUserInfo string `form:"wf_commit_user_info" json:"wf_commit_user_info"`
	WfApproveNo      string `form:"wf_approve_no" json:"wf_approve_no"`
	WfVersion        string `form:"wf_version" json:"wf_version"`
	FormIdUuid       string `form:"form_id_uuid" json:"form_id_uuid"`
	WfNodeType       string `form:"wf_node_type" json:"wf_node_type"`
	WfNodeId         string `form:"wf_node_id" json:"wf_node_id"`
	WfNodeTitle      string `form:"wf_node_title" json:"wf_node_title"`
	ApproveMethod    int    `form:"approve_method" json:"approve_method"`
	WfCommitUserId   int    `form:"wf_commit_user_id" json:"wf_commit_user_id"`
	MentionUserIds   string `form:"mention_user_ids" json:"mention_user_ids"`
	WfApproveIdeas   string `form:"wf_approve_ideas" json:"wf_approve_ideas"`
	WfNo             string `form:"wf_no" json:"wf_no"`
	WfName           string `form:"wf_name" json:"wf_name"`
	PageCode         string `form:"page_code" json:"page_code"`
	SqlCode          string `json:"sql_code"`
}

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
	FormIdUuid                string `json:"form_id_uuid"`
	WfApproveNo               string `json:"wf_approve_no"`
	WfNodeType                string `json:"wf_node_type"`
	WfCurNodeId               string `json:"wf_cur_node_id"`
	WfCurNodeTitle            string `json:"wf_cur_node_title"`
	ApproveMethod             int    `json:"approve_method"`
	ApproveMethodName         string `json:"approve_method_name"`
	ApproveIdeas              string `json:"approve_ideas"`
	ApproveFinalUsers         string `json:"approve_final_users"`
	ApproveFinalUsersRealName string `json:"approve_final_users_real_name"`
	WfStatus                  int    `json:"wf_status"`
	IntervFlag                int    `json:"interv_flag"`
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
	WfStatus          int    `json:"wf_status"`
}

// 查询当前审批步骤信息
type WfCurApproveStepInfo struct {
	WfStepItem               WfStepItem            `json:"wf_step_item"`
	ApproveActionParams      []ApproveActionParams `json:"approve_action_params"`
	HistoryApproveStepDetail []historyApproveStep  `json:"history_approve_step_detail"`
}

// 节点审批人列表
type NodeJoinUsers struct {
	Id          int    `json:"id"`
	UserName    string `json:"user_name"`
	RealName    string `json:"real_name"`
	WfPriority  int    `json:"wf_priority"`
	ProxyUserId int    `json:"proxy_user_id"` // 原始审批人设置的流程代理人id，0 表示没有设置代理人
}

// 当前步骤表与审批人关联表
type WfApproveCurrentStepJoinUser struct {
	Id                              int64 `json:"id"`
	Fid                             int64 `json:"fid"`
	WfApproveStepCurrentJoinUsersId int64 `json:"wf_approve_step_current_join_users_id"` // 参与审批当前步骤的子表id
	FkJoinUsersId                   int64 `json:"fk_join_users_id"`                      // 审批人id
	WfPriority                      int64 `json:"wf_priority"`
	Status                          int64 `json:"status"`
	AddSignatureUsersId             int64 `json:"add_signature_users_id"` // 是否为加签人员
}

// 参与审批人
type JoinApproveUsers struct {
	RealNames      string `json:"real_names"`
	FkJoinUsersIds string `json:"fk_join_users_ids"`
}

// 删除流程时 - 出错信息
const DelWfByApproveNoErr = "删除指定流程编号的所有数据出错，请联系管理员排查日志"

// 节点绑定的sql事件
type ApproveNodeBindSql struct {
	NodeId    string `json:"node_id"`
	EventType string `json:"event_type"`
	SqlCode   string `json:"sql_code"`
	Sort      int    `json:"sort"`
}

// 流程干预 - 可被干预的审批节点列表项(tb_wf_approve_step_current)
type WfInterventionStepItem struct {
	Id                        int64  `json:"id"`
	Fid                       int64  `json:"fid"`
	WfTitle                   string `json:"wf_title"`
	WfSubTitle                string `json:"wf_sub_title"`
	WfApproveNo               string `json:"wf_approve_no"`
	WfVersion                 string `json:"wf_version"`
	FormIdUuid                string `json:"form_id_uuid"`
	WfNodeType                string `json:"wf_node_type"`
	WfCurNodeId               string `json:"wf_cur_node_id"`
	WfCurNodeTitle            string `json:"wf_cur_node_title"`
	ApproveMethod             int    `json:"approve_method"`
	ApproveMethodName         string `json:"approve_method_name"`
	ApproveFinalUsers         string `json:"approve_final_users"`
	ApproveFinalUsersRealName string `json:"approve_final_users_real_name"`
	Status                    int    `json:"status"`
	CreatedAt                 string `json:"created_at"` // 时间日期直接按照字符串处理即可
	UpdatedAt                 string `json:"updated_at"`
}

// 流程干预 - 当前步骤审批人列表项(tb_wf_approve_step_current_join_users 关联 tb_users)
type WfInterventionStepJoinUserItem struct {
	Id                       int64  `json:"id"`
	FkWfApproveStepCurrentId int64  `json:"fk_wf_approve_step_current_id"`
	FkJoinUsersId            int64  `json:"fk_join_users_id"`
	WfPriority               int64  `json:"wf_priority"`
	Status                   int64  `json:"status"` // 0=未审核，1=已审核
	UserName                 string `json:"user_name"`
	RealName                 string `json:"real_name"`
}

// 定时节点-数据列表
type TimerNode struct {
	Id                 int64  `json:"id"`
	Fid                int64  `json:"fid"`
	WfTitle            string `json:"wf_title"`
	WfSubTitle         string `json:"wf_sub_title"`
	WfApproveNo        string `json:"wf_approve_no"`
	WfPageCode         string `json:"wf_page_code"`
	WfVersion          string `json:"wf_version"`
	FormIdUuid         string `json:"form_id_uuid"`
	WfNodeType         string `json:"wf_node_type"`
	WfCurNodeId        string `json:"wf_cur_node_id"`
	WfCurNodeTitle     string `json:"wf_cur_node_title"`
	ApproveMethod      int    `json:"approve_method"`
	ApproveMethodName  string `json:"approve_method_name"`
	ApproveSetUserList string `json:"approve_set_user_list"`
	UpdatedAt          string `json:"updated_at"`
}
