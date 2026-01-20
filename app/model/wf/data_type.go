package wf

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
	WfApproveStepCurrentId int64  `json:"wf_approve_step_current_id"` // 当前审批表的id
	WfApproveNo            string `json:"wf_approve_no"`
	WfNodeType             string `json:"wf_node_type"`
	WfCurNodeId            string `json:"wf_cur_node_id"`
	WfCurNodeTitle         string `json:"wf_cur_node_title"`
	ApproveMethod          int    `json:"approve_method"`
	ApproveMethodName      string `json:"approve_method_name"`
	ApproveIdeas           string `json:"approve_ideas"`
	FkAddUserIds           string `json:"fk_add_user_ids"`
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
	CreatedAt         string `json:"created_at"`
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

// 审批步骤操作  - 相关的表
//1.审批步骤记录历史表：
//   CREATE TABLE `tb_wf_approve_step_history` (
//  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
//  `wf_approve_no` varchar(64) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '工作流审批编号',
//  `wf_node_type` varchar(64) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '流程节点类型',
//  `wf_node_id` varchar(128) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '流程节点id',
//  `wf_cur_node_title` varchar(128) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '流程节点标题',
//  `is_view` tinyint(1) DEFAULT 0 COMMENT '是否查看',
//  `fk_approve_user_id` int(11) DEFAULT 0 COMMENT '外键-审批人id',
//  `approve_action` varchar(64) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '审批人动作',
//  `approve_ideas` text COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '审批人意见',
//  PRIMARY KEY (`id`)
//) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

//2.流程当前信息记录表
//CREATE TABLE `tb_wf_approve_step_current` (
//`id` int(10) unsigned NOT NULL AUTO_INCREMENT,
//`wf_approve_no` varchar(64) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '工作流审批编号-表单启动审批后会产生该编号',
//`wf_node_type` varchar(64) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '当前流程节点类型',
//`wf_cur_node_id` varchar(128) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '当前流程节点id',
//`wf_cur_node_title` varchar(128) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '当前流程节点标题',
//`fk_wf_design_info_id` int(10) unsigned NOT NULL DEFAULT 0 COMMENT '外键_流程设计表id',
//`approve_method` int(11) DEFAULT 1 COMMENT '审批方式：1-单人单审，2-多人单审，3-多人并审，4-多人串审',
//`approve_set_user_list` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '指定的审批人员列表',
//`approve_set_post_list` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '指定的审批岗位列表',
//`approve_find_user_by_sql_expr` text COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '通过sql查询审批人(模板)',
//`approve_find_user_by_sql_expr_replaced` text COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '实际审批人-sql查询语句',
//`exclude_users` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '排除审批人',
//`remark` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT '',
//`created_at` datetime DEFAULT current_timestamp(),
//`updated_at` datetime DEFAULT current_timestamp(),
//PRIMARY KEY (`id`)
//) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

//3.流程当前信息记录表 - 关联的已经审批过的完整流程信息表
//CREATE TABLE `tb_wf_approve_step_current_rela_full_graph` (
//`id` int(10) unsigned NOT NULL AUTO_INCREMENT,
//`wf_approve_no` varchar(64) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '工作流审批编号',
//`wf_no` varchar(64) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '工作流编码',
//`wf_name` varchar(128) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '工作流名称',
//`wf_version` varchar(32) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '工作流版本',
//`page_name` varchar(64) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '绑定的页面组件名称',
//`page_code` varchar(64) COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '绑定的页面组件code',
//`wf_graph` mediumtext COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '流程图节点+线信息',
//`wf_node_set` mediumtext COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '流程图节点配置信息',
//`created_at` datetime DEFAULT current_timestamp(),
//`updated_at` datetime DEFAULT current_timestamp(),
//PRIMARY KEY (`id`)
//) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
