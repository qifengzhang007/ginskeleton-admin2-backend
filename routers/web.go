package routers

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/controller/captcha"
	"ginskeleton/app/http/controller/web"
	"ginskeleton/app/http/controller/web/wf_ctrl"
	"ginskeleton/app/http/middleware/authorization"
	"ginskeleton/app/http/middleware/cors"
	"ginskeleton/app/http/middleware/operate_log"
	validatorFactory "ginskeleton/app/http/validator/core/factory"
	"ginskeleton/app/utils/gin_release"
	"ginskeleton/app/utils/response"
	"net/http"

	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 该路由主要设置 后台管理系统等后端应用路由

func InitWebRouter() *gin.Engine {
	var router *gin.Engine
	// 非调试模式（生产模式） 日志写到日志文件
	if variable.ConfigYml.GetBool("AppDebug") == false {
		//1.gin自行记录接口访问日志，不需要nginx，如果开启以下3行，那么请屏蔽第 34 行代码
		//gin.DisableConsoleColor()
		//f, _ := os.Create(variable.BasePath + variable.ConfigYml.GetString("Logs.GinLogName"))
		//gin.DefaultWriter = io.MultiWriter(f)

		//【生产模式】
		// 根据 gin 官方的说明：[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.
		// 如果部署到生产环境，请使用以下模式：
		// 1.生产模式(release) 和开发模式的变化主要是禁用 gin 记录接口访问日志，
		// 2.go服务就必须使用nginx作为前置代理服务，这样也方便实现负载均衡
		// 3.如果程序发生 panic 等异常使用自定义的 panic 恢复中间件拦截、记录到日志
		router = gin_release.ReleaseRouter()
	} else {
		// 调试模式，开启 pprof 包，便于开发阶段分析程序性能
		router = gin.Default()
		pprof.Register(router)
	}

	// 设置可信任的代理服务器列表,gin (2021-11-24发布的v1.7.7版本之后出的新功能)
	if variable.ConfigYml.GetInt("HttpServer.TrustProxies.IsOpen") == 1 {
		if err := router.SetTrustedProxies(variable.ConfigYml.GetStringSlice("HttpServer.TrustProxies.ProxyServerList")); err != nil {
			variable.ZapLog.Error(consts.GinSetTrustProxyError, zap.Error(err))
		}
	} else {
		_ = router.SetTrustedProxies(nil)
	}

	//根据配置进行设置跨域
	if variable.ConfigYml.GetBool("HttpServer.AllowCrossDomain") {
		router.Use(cors.Next())
	}

	router.GET("/", func(context *gin.Context) {
		context.String(http.StatusOK, "GinSkeleton-Admin-Backend")
	})

	//处理静态资源
	router.Static("/public", "./public") //  定义静态资源路由与实际目录映射关系

	// 创建一个调试路由 - 测试定时任务-提交流畅审批中的定时节点
	router.GET("/debug", wf_ctrl.Debug)

	// 验证码路由
	verifyCode := router.Group("captcha")
	{
		// 验证码业务，该业务无需专门校验参数，所以可以直接调用控制器
		verifyCode.GET("/", (&captcha.Captcha{}).GenerateId)                          //  获取验证码ID
		verifyCode.GET("/:captcha_id", (&captcha.Captcha{}).GetImg)                   // 获取图像地址
		verifyCode.GET("/:captcha_id/:captcha_value", (&captcha.Captcha{}).CheckCode) // 校验验证码
	}
	//  创建一个后端接口路由组
	backend := router.Group("admin")
	{
		// 创建一个websocket,如果ws需要账号密码登录才能使用，就写在需要鉴权的分组，这里暂定是开放式的，不需要严格鉴权，我们简单验证一下token值
		backend.GET("ws", validatorFactory.Create(consts.ValidatorPrefix+"WebsocketConnect"))

		//  【不需要token】中间件验证的路由  用户注册、登录
		noAuth := backend.Group("users") //authorization.CheckCasbinAuth()
		{
			// 用户登录路由
			// 关于路由的第二个参数用法说明
			// 1.编写一个表单参数验证器结构体，参见代码：   app/http/validator/web/users/register.go
			// 2.将以上表单参数验证器注册，遵守 键 =》值 格式注册即可 ，app/http/validator/common/register_validator/register_validator.go  20行就是注册时候的键 consts.ValidatorPrefix+"UsersRegister"
			// 3.按照注册时的键，直接从容器调用即可 ：validatorFactory.Create(consts.ValidatorPrefix+"UsersRegister")
			//noAuth.POST("register", validatorFactory.Create(consts.ValidatorPrefix+"UsersRegister")) // 将公开注册渠道关闭
			noAuth.Use(authorization.CheckCaptchaAuth()).POST("login", validatorFactory.Create(consts.ValidatorPrefix+"UsersLogin"))
		}

		// 刷新token
		refreshToken := backend.Group("users")
		{
			// 刷新token，当过期的token在允许失效的延长时间范围内，用旧token换取新token
			refreshToken.Use(authorization.RefreshTokenConditionCheck()).POST("refreshtoken", validatorFactory.Create(consts.ValidatorPrefix+"RefreshToken"))
		}

		// 第三方外部报表请求的地址-鉴权校验路由
		thridReport := backend.Group("thrid_report_url")
		{
			// 凡是能通过token校验+报表请求地址校验的，说明用户有权限访问该报表
			thridReport.Use(authorization.CheckTokenAuth(), authorization.CheckCasbinAuthForThridReport()).POST("is_allow_visitor", func(context *gin.Context) {
				response.Success(context, "ok", nil)
			})
		}

		// 【需要token】中间件验证的路由
		backend.Use(authorization.CheckTokenAuth(), authorization.CheckCasbinAuth())
		{
			// 用户组路由
			users := backend.Group("users")
			{
				// 查询用户列表
				// 这里的验证器直接从容器获取，是因为程序启动时，将验证器注册在了容器，具体代码位置：app\http\validator\common\register_validator\web_register_validator.go
				users.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"UserList"))
				// 新增 + 开启操作审计日志
				users.POST("create", operate_log.RecordOperate(), validatorFactory.Create(consts.ValidatorPrefix+"UserCreate"))
				// 更新 + 开启操作审计日志
				users.POST("edit", operate_log.RecordOperate(), validatorFactory.Create(consts.ValidatorPrefix+"UserEdit"))
				// 删除 + 开启操作审计日志
				users.POST("destroy", operate_log.RecordOperate(), validatorFactory.Create(consts.ValidatorPrefix+"UserDestroy"))
				// 用户获取动态菜单
				users.GET("info", (&web.Users{}).UserInfo)
				// 获取个人信息，每个用户获取属于自己的账号信息
				users.GET("personal_info", (&web.Users{}).GetPersonalInfo)
				// 编辑个人信息
				users.POST("personal_edit", validatorFactory.Create(consts.ValidatorPrefix+"UserEdit"))
				// 用户获取视图页面拥有的权限按钮
				users.GET("has_view_button_list", validatorFactory.Create(consts.ValidatorPrefix+"ViewButtonList"))
			}
			//文件上传公共路由
			uploadFiles := backend.Group("upload")
			{
				// 上传文件
				uploadFiles.POST("files", validatorFactory.Create(consts.ValidatorPrefix+"UploadFiles"))
			}
			// 组织机构、岗位
			authOrganizationPost := backend.Group("organization")
			{
				// 根据fid查询组织机构、岗位列表
				authOrganizationPost.GET("get_by_fid", validatorFactory.Create(consts.ValidatorPrefix+"OrgPostGetByFid"))
				// 根据组织机构名称查询组织机构列表
				authOrganizationPost.GET("get_org_list_by_names", validatorFactory.Create(consts.ValidatorPrefix+"OrgPostListByNames"))
				// 查询组织机构、岗位列表
				authOrganizationPost.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"OrgPostList"))
				// 新增组织机构、岗位
				authOrganizationPost.POST("create", validatorFactory.Create(consts.ValidatorPrefix+"OrgPostCreate"))
				// 更新组织机构、岗位
				authOrganizationPost.POST("edit", validatorFactory.Create(consts.ValidatorPrefix+"OrgPostEdit"))
				// 删除组织机构、岗位
				authOrganizationPost.POST("destroy", validatorFactory.Create(consts.ValidatorPrefix+"OrgPostDestroy"))
			}
			// 岗位成员
			postMembers := backend.Group("post_members")
			{
				// 查询岗位成员列表
				postMembers.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"PostMembersList"))
				// 新增岗位成员
				postMembers.POST("create", validatorFactory.Create(consts.ValidatorPrefix+"PostMembersCreate"))
				// 更新岗位成员
				postMembers.POST("edit", validatorFactory.Create(consts.ValidatorPrefix+"PostMembersEdit"))
				// 删除岗位成员
				postMembers.POST("destroy", validatorFactory.Create(consts.ValidatorPrefix+"PostMembersDestroy"))
				// 查询岗位扩展的数据权限节点
				postMembers.GET("extra_org_list", validatorFactory.Create(consts.ValidatorPrefix+"PostMembersExtraOrgList"))
			}

			// 按钮公共模块
			buttonCnEn := backend.Group("button_cn_en")
			{
				// 查询按钮公共模块列表
				buttonCnEn.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"ButtonCnEnList"))
			}

			// 系统菜单
			systemMenuList := backend.Group("system_menu")
			{
				// 根据fid查询系统菜单列表
				systemMenuList.GET("get_by_fid", validatorFactory.Create(consts.ValidatorPrefix+"SystemMenuGetByFid"))
				// 查询系统菜单列表
				systemMenuList.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"SystemMenuList"))
				// 新增系统菜单
				systemMenuList.POST("create", validatorFactory.Create(consts.ValidatorPrefix+"SystemMenuCreate"))
				// 更新系统菜单
				systemMenuList.POST("edit", validatorFactory.Create(consts.ValidatorPrefix+"SystemMenuEdit"))
				// 删除系统菜单
				systemMenuList.POST("destroy", validatorFactory.Create(consts.ValidatorPrefix+"SystemMenuDestroy"))
				//系统菜单拥有的待分配所有权限按钮
				systemMenuList.GET("mount_auth_button", validatorFactory.Create(consts.ValidatorPrefix+"SysMenuMountButton"))

				// 为部门、岗位分配菜单、按钮权限
				systemMenuList.POST("assgin_to_org", validatorFactory.Create(consts.ValidatorPrefix+"AssginSystemMenuToOrg"))
				// 删除已分配给部门岗位的系统菜单、按钮
				systemMenuList.POST("del_auth_from_org", validatorFactory.Create(consts.ValidatorPrefix+"DelAuthFromOrg"))

				//待分配系统菜单、按钮属性列表
				systemMenuList.GET("all_list", validatorFactory.Create(consts.ValidatorPrefix+"SystemMenuListAllList"))
				// 已分配给部门、岗位的菜单、按钮
				systemMenuList.GET("assgined_list", validatorFactory.Create(consts.ValidatorPrefix+"AssginedSystemMenuList"))
			}
			// 权限分析
			authAnalysis := backend.Group("auth_analysis")
			{
				// 查询用户拥有的岗位列表
				authAnalysis.GET("user_list_with_post", validatorFactory.Create(consts.ValidatorPrefix+"UserListWithPost"))
				// 查询用户已分配的权限列表
				authAnalysis.GET("has_auth_list", validatorFactory.Create(consts.ValidatorPrefix+"OrgPostGetByUserId"))
				// 查询用户垂直岗位名称
				authAnalysis.GET("user_with_vertical_post_name", validatorFactory.Create(consts.ValidatorPrefix+"VerticalPostName"))
				// 模拟其他用户登录
				authAnalysis.POST("moc_other_user", validatorFactory.Create(consts.ValidatorPrefix+"UserMocOtherUser"))
			}
			// 按钮模块
			button := backend.Group("button")
			{
				// 查询
				button.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"ButtonList"))
				// 新增
				button.POST("create", validatorFactory.Create(consts.ValidatorPrefix+"ButtonCreate"))
				// 更新
				button.POST("edit", validatorFactory.Create(consts.ValidatorPrefix+"ButtonEdit"))
				// 删除
				button.POST("destroy", validatorFactory.Create(consts.ValidatorPrefix+"ButtonDestroy"))
			}
			// 省份城市
			provinceCity := backend.Group("province_city")
			{
				// 查询
				provinceCity.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"ProvinceCityList"))
				// 新增
				provinceCity.POST("create", validatorFactory.Create(consts.ValidatorPrefix+"ProvinceCityCreate"))
				// 更新
				provinceCity.POST("edit", validatorFactory.Create(consts.ValidatorPrefix+"ProvinceCityEdit"))
				// 删除
				provinceCity.POST("destroy", validatorFactory.Create(consts.ValidatorPrefix+"ProvinceCityDestroy"))
				// 根据id查询子级数据
				provinceCity.GET("get_sublist", validatorFactory.Create(consts.ValidatorPrefix+"ProvinceCitySubList"))
			}
			// 流程待办消息-首页展示时需要排除的人员
			excludeUsers := backend.Group("index_wait_hand_msg_exclude_users")
			{
				// 查询
				excludeUsers.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"IndexWaitHandMsgExcludeUsersList"))
				// 新增 + 开启操作审计日志
				excludeUsers.POST("create", validatorFactory.Create(consts.ValidatorPrefix+"IndexWaitHandMsgExcludeUsersCreate"))
				// 更新 + 开启操作审计日志
				excludeUsers.POST("edit", validatorFactory.Create(consts.ValidatorPrefix+"IndexWaitHandMsgExcludeUsersEdit"))
				// 删除 + 开启操作审计日志
				excludeUsers.POST("destroy", validatorFactory.Create(consts.ValidatorPrefix+"IndexWaitHandMsgExcludeUsersDestroy"))
			}
			// 操作审计日志
			operateLog := backend.Group("operate_log")
			{
				// 查询（支持关键词模糊匹配：用户账号、url、form、body 参数）
				operateLog.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"OperateLogList"))
			}
			// 工作流模板设计 - 相关的路由
			wfDesign := backend.Group("wf_design")
			{
				// 查询单条工作流模板设计详情
				wfDesign.GET("get_one", validatorFactory.Create(consts.ValidatorPrefix+"WfDesignGetOne"))
				// 查询工作流模板设计列表
				wfDesign.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"WfDesignList"))
				// 新增工作流模板设计
				wfDesign.POST("create", validatorFactory.Create(consts.ValidatorPrefix+"WfDesignCreate"))
				// 更新工作流模板设计
				wfDesign.POST("edit", validatorFactory.Create(consts.ValidatorPrefix+"WfDesignEdit"))
				// 删除工作流模板设计
				wfDesign.POST("destroy", validatorFactory.Create(consts.ValidatorPrefix+"WfDesignDestroy"))
			}
			// 工作流审批操作
			wfApprove := backend.Group("wf_approve")
			{
				// 查询工作流当前步骤信息
				wfApprove.GET("get_cur_step_info", validatorFactory.Create(consts.ValidatorPrefix+"WfApproveGetCurStepInfo"))
				// 处理工作流操作动作(正常的提交、退回到上一步等)
				wfApprove.POST("handler_action", validatorFactory.Create(consts.ValidatorPrefix+"WfHandlerApproveAction"))
				// 保存当前步骤审批信息
				wfApprove.POST("save_current_step", validatorFactory.Create(consts.ValidatorPrefix+"WfSaveCurrentStep"))
				// 撤回 + 退回到开始节点
				wfApprove.POST("recall_backtostart", validatorFactory.Create(consts.ValidatorPrefix+"WfRecall"))
				// 提交时支持 加签（前置）
				wfApprove.POST("cur_step_add_approve_user", validatorFactory.Create(consts.ValidatorPrefix+"AdditionApproveUsers"))
				// 工作流完成 - 抄送流程
				wfApprove.POST("wf_finish_notify", validatorFactory.Create(consts.ValidatorPrefix+"WfFiinishNotice"))
				// 阅读流程 - 将该流程编号下属于当前用户的知会消息全部置为已读(只需流程编号)
				wfApprove.POST("read_mention_msg", validatorFactory.Create(consts.ValidatorPrefix+"WfReadMentionMsg"))
				// 中止流程
				wfApprove.POST("wf_abort", validatorFactory.Create(consts.ValidatorPrefix+"WfWfAbort"))
				// 流程干预 - 根据流程审批编号查询该流程可以被干预的所有审批节点
				wfApprove.GET("intervention_steps", validatorFactory.Create(consts.ValidatorPrefix+"WfInterventionSteps"))
				// 流程干预 - 根据前端选中步骤的id查询该步骤的审批人信息
				wfApprove.GET("intervention_step_join_users", validatorFactory.Create(consts.ValidatorPrefix+"WfInterventionStepJoinUsers"))
				// 流程干预 - 干预确认(参数使用json方式一次性提交)
				wfApprove.POST("intervention_confirm", validatorFactory.Create(consts.ValidatorPrefix+"WfInterventionConfirm"))
				// 删除流程
				wfApprove.POST("wf_destroy", validatorFactory.Create(consts.ValidatorPrefix+"WfWfDestroy"))

			}
			// 工作流管理
			wfManage := backend.Group("wf_manage")
			{
				// 查询工作流管理列表
				wfManage.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"WfManageList"))
				// 查询我的待办列表
				wfManage.GET("my_wait_list", validatorFactory.Create(consts.ValidatorPrefix+"WfMyWaitList"))
				// 根据业务表单编码 + id 查询被审批的不同业务表的单条数据
				wfManage.GET("get_business_one_item", validatorFactory.Create(consts.ValidatorPrefix+"WfGetBusinessOneItem"))

			}
			// 请假业务表单
			leaveRequest := backend.Group("leave_request")
			{
				// 查询
				leaveRequest.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"LeaveRequestList"))
				// 新增
				leaveRequest.POST("create", validatorFactory.Create(consts.ValidatorPrefix+"LeaveRequestCreate"))
				// 更新
				leaveRequest.POST("edit", validatorFactory.Create(consts.ValidatorPrefix+"LeaveRequestEdit"))
				// 删除
				leaveRequest.POST("destroy", validatorFactory.Create(consts.ValidatorPrefix+"LeaveRequestDestroy"))
			}

			// 采购合同（主表+明细子表） - 需要审批流程
			purchaseContract := backend.Group("purchase_contract")
			{
				// 查询采购合同列表
				purchaseContract.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"PurchaseContractList"))
				// 新增 + 开启操作审计日志
				purchaseContract.POST("create", validatorFactory.Create(consts.ValidatorPrefix+"PurchaseContractCreate"))
				// 更新 + 开启操作审计日志
				purchaseContract.POST("edit", validatorFactory.Create(consts.ValidatorPrefix+"PurchaseContractEdit"))
				// 批量删除 + 开启操作审计日志
				purchaseContract.POST("destroy", validatorFactory.Create(consts.ValidatorPrefix+"PurchaseContractDestroy"))
				// 根据主表id查询明细子表数据
				purchaseContract.GET("children_list", validatorFactory.Create(consts.ValidatorPrefix+"PurchaseContractChildrenList"))
			}

			// 主表 + 子表的curd操作 - 示例
			// 1.绩效 - 员工职级
			// demoTbSubTb := backend.Group("demo_tb_sub_tb")
			// {
			// 	// 查询
			// 	demoTbSubTb.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"EmployeeLevelList"))
			// 	// 新增
			// 	demoTbSubTb.POST("create", validatorFactory.Create(consts.ValidatorPrefix+"EmployeeLevelCreate"))
			// 	// 更新
			// 	demoTbSubTb.POST("edit", validatorFactory.Create(consts.ValidatorPrefix+"EmployeeLevelEdit"))
			// 	// 批量删除
			// 	demoTbSubTb.POST("destroy", validatorFactory.Create(consts.ValidatorPrefix+"EmployeeLevelDestroy"))
			// 	// 查询子表数据 - 职级分数分布控制
			// 	demoTbSubTb.GET("children_list", validatorFactory.Create(consts.ValidatorPrefix+"EmployeeLevelChildrenList"))
			// }

		}
	}
	return router
}
