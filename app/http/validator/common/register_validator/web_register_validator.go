package register_validator

import (
	"ginskeleton/app/core/container"
	"ginskeleton/app/global/consts"
	"ginskeleton/app/http/validator/common/upload_files"
	"ginskeleton/app/http/validator/common/websocket"
	"ginskeleton/app/http/validator/web/auth/analysis"
	"ginskeleton/app/http/validator/web/auth/button"
	"ginskeleton/app/http/validator/web/auth/button_en_cn"
	"ginskeleton/app/http/validator/web/auth/operate_log"
	"ginskeleton/app/http/validator/web/auth/org_post"
	"ginskeleton/app/http/validator/web/auth/post_members"
	"ginskeleton/app/http/validator/web/auth/system_menu"
	"ginskeleton/app/http/validator/web/business_rela_wf"
	"ginskeleton/app/http/validator/web/demo_table_sub_table_vali"
	"ginskeleton/app/http/validator/web/index_wait_hand_msg_exclude_users"
	"ginskeleton/app/http/validator/web/province_city"
	"ginskeleton/app/http/validator/web/purchase_contract_vali"
	"ginskeleton/app/http/validator/web/users"
	"ginskeleton/app/http/validator/web/wf_vali/wf_approve"
	"ginskeleton/app/http/validator/web/wf_vali/wf_design"
	"ginskeleton/app/http/validator/web/wf_vali/wf_manage"
)

// 各个业务模块验证器必须进行注册（初始化），程序启动时会自动加载到容器
// 注意：containers 底层是一个 map，在整个项目中只有一个实例，api注册的验证器和web注册的验证器共用，
// 因此，如果一个表单参数验证器校验的参数相同，那么在api和web中只需要注册一次即可。
func WebRegisterValidator() {
	//创建容器
	containers := container.CreateContainersFactory()

	//  key 按照前缀+模块+验证动作 格式，将各个模块验证注册在容器
	var key string

	// Users 模块表单验证器按照 key => value 形式注册在容器，方便路由模块中调用

	//key = consts.ValidatorPrefix + "UsersRegister"  // 关闭通过公共接口注册用户
	//containers.Set(key, users.Register{})

	key = consts.ValidatorPrefix + "UsersLogin"
	containers.Set(key, users.Login{})

	key = consts.ValidatorPrefix + "RefreshToken"
	containers.Set(key, users.RefreshToken{})

	// Users基本操作（CURD）
	{
		key = consts.ValidatorPrefix + "UserList"
		containers.Set(key, users.List{})
		key = consts.ValidatorPrefix + "UserCreate"
		containers.Set(key, users.Create{})
		key = consts.ValidatorPrefix + "UserEdit"
		containers.Set(key, users.Edit{})
		key = consts.ValidatorPrefix + "UserDestroy"
		containers.Set(key, users.Destroy{})

		// 用户打开一个菜单对应的页面地址时，拥有权限的按钮列表
		key = consts.ValidatorPrefix + "ViewButtonList"
		containers.Set(key, users.ViewButtonList{})
	}
	// 文件上传
	key = consts.ValidatorPrefix + "UploadFiles"
	containers.Set(key, upload_files.UpFiles{})

	// Websocket 连接验证器
	key = consts.ValidatorPrefix + "WebsocketConnect"
	containers.Set(key, websocket.Connect{})

	//组织结构部分
	{
		key = consts.ValidatorPrefix + "OrgPostList"
		containers.Set(key, org_post.OrgPostList{})
		key = consts.ValidatorPrefix + "OrgPostListByNames"
		containers.Set(key, org_post.OrgPostListByNames{})

		key = consts.ValidatorPrefix + "OrgPostCreate"
		containers.Set(key, org_post.OrgPostCreate{})

		key = consts.ValidatorPrefix + "OrgPostGetByFid"
		containers.Set(key, org_post.OrgPostGetByFid{})

		key = consts.ValidatorPrefix + "OrgPostEdit"
		containers.Set(key, org_post.OrgPostEdit{})

		key = consts.ValidatorPrefix + "OrgPostDestroy"
		containers.Set(key, org_post.OrgPostDestroy{})

	}
	// 按钮公共接口
	{
		key = consts.ValidatorPrefix + "ButtonCnEnList"
		containers.Set(key, button_en_cn.ButtonCnEnList{})
	}

	// 操作审计日志
	{
		key = consts.ValidatorPrefix + "OperateLogList"
		containers.Set(key, operate_log.OperateLogList{})
	}

	// 系统菜单相关的全部接口验证器
	{
		key = consts.ValidatorPrefix + "SystemMenuList"
		containers.Set(key, system_menu.SystemMenuList{})

		key = consts.ValidatorPrefix + "SystemMenuCreate"
		containers.Set(key, system_menu.SystemMenuCreate{})

		key = consts.ValidatorPrefix + "SystemMenuEdit"
		containers.Set(key, system_menu.SystemMenuEdit{})

		key = consts.ValidatorPrefix + "SystemMenuDestroy"
		containers.Set(key, system_menu.SystemMenuDestroy{})

		key = consts.ValidatorPrefix + "SystemMenuGetByFid"
		containers.Set(key, system_menu.SystemMenuGetByFid{})
		// 系统菜单拥有可被分配的全部按钮列表
		key = consts.ValidatorPrefix + "SysMenuMountButton"
		containers.Set(key, system_menu.SysMenuMountButton{})
	}

	// 权限分配
	{
		key = consts.ValidatorPrefix + "SystemMenuListAllList"
		containers.Set(key, system_menu.SystemMenuListAllList{})

		key = consts.ValidatorPrefix + "AssginedSystemMenuList"
		containers.Set(key, system_menu.AssginedSystemMenuList{})

		key = consts.ValidatorPrefix + "AssginSystemMenuToOrg"
		containers.Set(key, system_menu.AssginSystemMenuToOrg{})

		key = consts.ValidatorPrefix + "DelAuthFromOrg"
		containers.Set(key, system_menu.DelAuthFromOrg{})
	}

	// 权限分析（左侧带岗位信息的用户列表+右侧用户权限来源）
	{
		key = consts.ValidatorPrefix + "UserListWithPost"
		containers.Set(key, analysis.UserListWithPost{})
		key = consts.ValidatorPrefix + "OrgPostGetByUserId"
		containers.Set(key, analysis.OrgPostGetByUserId{})

		key = consts.ValidatorPrefix + "VerticalPostName"
		containers.Set(key, users.UserWithVerticalPostName{})
		key = consts.ValidatorPrefix + "UserMocOtherUser"
		containers.Set(key, users.UserMocOtherUser{})
	}
	//6.岗位成员表
	{
		key = consts.ValidatorPrefix + "PostMembersList"
		containers.Set(key, post_members.PostMembersList{})
		key = consts.ValidatorPrefix + "PostMembersCreate"
		containers.Set(key, post_members.PostMembersCreate{})
		key = consts.ValidatorPrefix + "PostMembersEdit"
		containers.Set(key, post_members.PostMembersEdit{})
		key = consts.ValidatorPrefix + "PostMembersDestroy"
		containers.Set(key, post_members.PostMembersDestroy{})
		key = consts.ValidatorPrefix + "PostMembersExtraOrgList"
		containers.Set(key, post_members.ExtraOrgList{})
	}

	//按钮部分
	{
		key = consts.ValidatorPrefix + "ButtonList"
		containers.Set(key, button.ButtonList{})
		key = consts.ValidatorPrefix + "ButtonCreate"
		containers.Set(key, button.ButtonCreate{})
		key = consts.ValidatorPrefix + "ButtonEdit"
		containers.Set(key, button.ButtonEdit{})
		key = consts.ValidatorPrefix + "ButtonDestroy"
		containers.Set(key, button.ButtonDestroy{})
	}

	// 流程待办消息-首页展示时需要排除的人员
	{
		key = consts.ValidatorPrefix + "IndexWaitHandMsgExcludeUsersList"
		containers.Set(key, index_wait_hand_msg_exclude_users.List{})
		key = consts.ValidatorPrefix + "IndexWaitHandMsgExcludeUsersCreate"
		containers.Set(key, index_wait_hand_msg_exclude_users.Create{})
		key = consts.ValidatorPrefix + "IndexWaitHandMsgExcludeUsersEdit"
		containers.Set(key, index_wait_hand_msg_exclude_users.Edit{})
		key = consts.ValidatorPrefix + "IndexWaitHandMsgExcludeUsersDestroy"
		containers.Set(key, index_wait_hand_msg_exclude_users.Destroy{})
	}

	// 省份城市(province_city)
	{
		key = consts.ValidatorPrefix + "ProvinceCityList"
		containers.Set(key, province_city.List{})
		key = consts.ValidatorPrefix + "ProvinceCityCreate"
		containers.Set(key, province_city.Create{})
		key = consts.ValidatorPrefix + "ProvinceCityEdit"
		containers.Set(key, province_city.Edit{})
		key = consts.ValidatorPrefix + "ProvinceCityDestroy"
		containers.Set(key, province_city.Destroy{})

		key = consts.ValidatorPrefix + "ProvinceCitySubList"
		containers.Set(key, province_city.SubList{})
	}

	// 工作流设计器相关的全部接口验证器
	{
		key = consts.ValidatorPrefix + "WfDesignList"
		containers.Set(key, wf_design.List{})
		key = consts.ValidatorPrefix + "WfDesignCreate"
		containers.Set(key, wf_design.Create{})
		key = consts.ValidatorPrefix + "WfDesignEdit"
		containers.Set(key, wf_design.Edit{})
		key = consts.ValidatorPrefix + "WfDesignDestroy"
		containers.Set(key, wf_design.Destroy{})
		key = consts.ValidatorPrefix + "WfDesignGetOne"
		containers.Set(key, wf_design.GetOne{})

		key = consts.ValidatorPrefix + "WfApproveGetCurStepInfo"
		containers.Set(key, wf_approve.GetCurStepInfo{})
		key = consts.ValidatorPrefix + "WfHandlerApproveAction"
		containers.Set(key, wf_approve.HandlerApproveAction{})
		key = consts.ValidatorPrefix + "WfSaveCurrentStep"
		containers.Set(key, wf_approve.WfSaveCurrentStep{})
		key = consts.ValidatorPrefix + "WfRecall"
		containers.Set(key, wf_approve.WfRecall{})
		key = consts.ValidatorPrefix + "AdditionApproveUsers"
		containers.Set(key, wf_approve.AdditionApproveUsers{})

		key = consts.ValidatorPrefix + "WfFiinishNotice"
		containers.Set(key, wf_approve.WfFinishNotice{})
		key = consts.ValidatorPrefix + "WfReadMentionMsg"
		containers.Set(key, wf_approve.WfReadMentionMsg{})
		key = consts.ValidatorPrefix + "WfWfAbort"
		containers.Set(key, wf_approve.WfAbort{})
		key = consts.ValidatorPrefix + "WfGetBusinessOneItem"
		containers.Set(key, wf_approve.GetBusinessOneItem{})

		// 流程干预相关：查询可被干预的审批节点、查询选中步骤审批人、干预确认(json整体提交)
		key = consts.ValidatorPrefix + "WfInterventionSteps"
		containers.Set(key, wf_approve.GetWfApproveStepsByApproveNo{})
		key = consts.ValidatorPrefix + "WfInterventionStepJoinUsers"
		containers.Set(key, wf_approve.GetCurrentStepJoinUsers{})
		key = consts.ValidatorPrefix + "WfInterventionConfirm"
		containers.Set(key, wf_approve.Intervention{})

		// 删除流程审批信息
		key = consts.ValidatorPrefix + "WfWfDestroy"
		containers.Set(key, wf_approve.WfDestroy{})

		//
		key = consts.ValidatorPrefix + "WfManageList"
		containers.Set(key, wf_manage.List{})
		key = consts.ValidatorPrefix + "WfMyWaitList"
		containers.Set(key, wf_manage.MyWaitList{})

	}

	// 请假表单
	{
		key = consts.ValidatorPrefix + "LeaveRequestList"
		containers.Set(key, business_rela_wf.LeaveRequestList{})
		key = consts.ValidatorPrefix + "LeaveRequestCreate"
		containers.Set(key, business_rela_wf.LeaveRequestCreate{})
		key = consts.ValidatorPrefix + "LeaveRequestEdit"
		containers.Set(key, business_rela_wf.LeaveRequestEdit{})
		key = consts.ValidatorPrefix + "LeaveRequestDestroy"
		containers.Set(key, business_rela_wf.LeaveRequestDestroy{})
	}

	//
	// 1.主表+子表的示例验证器注册
	{
		key = consts.ValidatorPrefix + "EmployeeLevelList"
		containers.Set(key, demo_table_sub_table_vali.List{})
		key = consts.ValidatorPrefix + "EmployeeLevelCreate"
		containers.Set(key, demo_table_sub_table_vali.Create{})
		key = consts.ValidatorPrefix + "EmployeeLevelEdit"
		containers.Set(key, demo_table_sub_table_vali.Edit{})
		key = consts.ValidatorPrefix + "EmployeeLevelDestroy"
		containers.Set(key, demo_table_sub_table_vali.Destroy{})
		// 查询子表 - 职级对应的分数分布
		key = consts.ValidatorPrefix + "EmployeeLevelChildrenList"
		containers.Set(key, demo_table_sub_table_vali.ChildrenList{})
	}

	// 采购合同（主表+明细子表）
	{
		key = consts.ValidatorPrefix + "PurchaseContractList"
		containers.Set(key, purchase_contract_vali.List{})
		key = consts.ValidatorPrefix + "PurchaseContractCreate"
		containers.Set(key, purchase_contract_vali.Create{})
		key = consts.ValidatorPrefix + "PurchaseContractEdit"
		containers.Set(key, purchase_contract_vali.Edit{})
		key = consts.ValidatorPrefix + "PurchaseContractDestroy"
		containers.Set(key, purchase_contract_vali.Destroy{})
		// 根据主表id查询明细子表
		key = consts.ValidatorPrefix + "PurchaseContractChildrenList"
		containers.Set(key, purchase_contract_vali.ChildrenList{})
	}

}
