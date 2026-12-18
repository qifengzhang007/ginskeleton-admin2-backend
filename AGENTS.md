##  项目概述
- 1、项目名称：gin-skeleton-admin2-backend ，属于 gin-skeleton-admin2 企业项目(CMS管理系统、企业门户网站等)开发骨架的后端api接口部分，也是一个项目的后端通用底座，基于此底座可以快速开发企业项目的后端api接口。
- 2、项目描述：本项目开发技术组合为 go、gin、gorm、mysql、redis、rabbitmq、zap、go-yaml等，有关技术栈语法请通过 mcp context7 自行阅读。
- 3、项目结构介绍,了解项目的意义在于后续开发新功能都可以按照以后模式组织项目架构：

```gin-skeleton-admin2-backend
// 项目骨架go代码目录介绍，以下目录结构的开始目录，也就是项目根目录以 go.mod 所在的文件为开始目录。
|-- app
|   |-- aop		// Aop切面demo代码段
|   |   -- users
|   |-- core		// 程序容器部分、用于表单参数器注册、配置文件存储等
|   |   |-- container
|   |   |-- destroy
|   |   -- event_manage
|   |-- global		// 全局变量以及常量、程序运行错误定义
|   |   |-- consts
|   |   |-- my_errors
|   |   -- variable
|   |-- http		// http相关代码段，主要为控制器、中间件、表单参数验证器
|   |   |-- controller
|   |   |-- middleware // 常用中间件，主要有：
|   |   |   |-- authorization // token鉴权中间件
|   |   |   |-- cors // cors、跨域中间件
|   |   |   |-- my_jwt // jwt 、token生成、校验等中间件
|   |   |   |-- operate_log // 操作审计日志中间件，自动记录用户操作日志
|   |   -- validator   // 接口请求参数验证器目录，用于校验用户请求参数是否符合要求
|   |   |   |-- api // 对应路由 routes/api.go 中的接口
|   |   |   |-- core // 参数验证器核心，实现数据绑定在上下文、约定所有参数验证器必须实现相同的接口函数。
|   |   |   |-- common // 公共验证器目录，用于校验公共参数是否符合要求
|   |   |   |   |-- register_validator // 将验证器函数注册在容器中，api、web 接口的验证器函数共用系统公共容器,api、web 分组中的接口参数相同，可以公用验证器 
|   |   |   |   |   |-- api_register_validator.go // 将api接口类的验证器函数注册在容器中
|   |   |   |   |   |-- web_register_validator.go // 将web接口类的验证器函数注册在容器中
|   |   |   |-- web // 对应路由 routes/web.go 中的接口
|   |-- grpc		// 开发grpc相关的目录
|   |   |-- client    // 开发 grpc 客户端
|   |   |-- server    // 开发 grpc 服务端
|   |-- model		// 数据库表模型
|   |   |-- base_model.go
|   |   |-- users
|   |         |-- users.go   // 用户模型的 curd 接口
|   |   |-- wf   // 业务流程审批动作、操作通用的代码
|   |         |-- xx*.go   // 负责驱动业务表单通过流程引擎执行向下、向后、加签等审批操作，该目录文件较多，代码相对繁杂，开发时需要先阅读代码才能准确理解具体的功能。
|   |   |-- wf_rela_business_hook   // 由于流程审批总是和业务表单强相关，该目录专门存储流程审批的各种动作相关的hook函数，由hook函数处理强相关业务逻辑。
|   |         |-- wf_**_hook.go   // 流程审批的各种动作相关的hook函数，更新等被流程审批的业务数据库表字段
|   |   |-- xxxx   // 其他业务目录
|   |         |-- xxxx.go   // 其他业务模型的 curd 接口
|   |-- service  // 需要对数据库返回结果进行二次加工、处理的逻辑
|   |   |-- auth_post_members  // 岗位成员数据的二次处理
|   |         |-- xxxx.go   // 数据的二次加工、处理
|   |   |-- third-api  // 需要对接第三方api即接口请放置在该目录下
|   |         |-- xxxx.go   // 对接不同的第三方api接口、处理
|   |-- utils	// 第三方依赖包封装层
|       |-- gorm_v2  // gorm_v2 数据库操作库对接
|       |-- zap_factory // zap日志库对接
|       |-- yml_config // yaml操作库对接
|       |-- redis_factory // redis操作库对接
|       |-- websocket // websocket操作库对接
|       |-- response // 对外统一响应格式
|       |-- rabbitmq // rabbitmq操作库对接
|       |-- ... // 其他第三方依赖包的封装层
|-- bootstrap	// 项目启动初始化代码段
|     |-- init.go
|-- cmd			// 项目入口，分别为门户站点(api)、cli命令模式、web后端入口文件、grpc服务入口文件
|   |-- api //  适合开发门户网站接口,不需要鉴权，例如：企业官方接口、服务公共的网站接口，需要全部开放的业务形态。
|   |   |-- main.go  // main函数入口文件
|   |-- cli // 适合开发命令模式的可执行程序
|   |   |-- main.go   // main函数入口文件
|   |-- web // 适合开发cms等后台管理系统的接口，一般是要求严格鉴权认证、安全性高的接口
|       |-- main.go   // main函数入口文件
|   |-- grpc // 适合开发 grpc 后台服务
|       |-- main.go   // main函数入口文件
|-- command		// cli命令模式代码目录
|   |-- 
|-- config		// 项目、数据库参数配置
|   |-- config.yml   // 系统配置文件
|   |-- docs_api.yml   // 配置后端接口mcp，前端ide(例如trae)可以实现自动查询后端接口文档、参数、返回值等信息。
|   |-- gorm_v2.yml  //本系统连接的数据库配置文件
|   |-- myconfig.yml  // 自定义配置文件
|   |-- rabbitmq.yml  // rabbitmq连接配置文件 
|   |-- redis.yml  // redis连接配置文件
|-- database  // 存放的是系统自带的数据库文件，提供了企业CMS开发所需要的基础通用功能数据库表，首次初始化项目时，导入该文件即可。
|-- docs		// 项目文档
|   |-- 
|-- go.mod
|-- go.sum
|-- public
|-- routers		// 后台和门户网站路由，每个路由文件中定义的路由组约等于一个业务(模块)，一个具体的路由约等于一个业务接口。
|   |-- api.go  // 定义开放式的api路由
|   |-- web.go  // 定义后台管理系统(cms)的路由，一般是要求严格鉴权认证、安全性高的接口
|   |-- grpc.go  // 定义grpc服务的路由,针对需要高性能、比较底层的服务场景
|-- storage		// 日志、资源存储目录
|   |-- log
|   |-- app
-- test// 单元测试目录，主要测试被引入的地方库在本项目是否能够正常工作
    |--
```

- 4、一个基本的 web api 接口代码，后端主线流程如下：
本系统中绝大部分xxxx模块的接口开发方式、维护方式都是相同的，请参考用户模块(users)的全生命周期示例代码即可。

```code

 // 定义xxx业务，路由组，以用户路由组为例，参考路径：routers\web.go
users := backend.Group("users") 
↓ ↓ ↓ 
users.GET("/list", validatorFactory.Create(consts.ValidatorPrefix+"UserList"))  // 定义用户列表接口
users.POST("/create", validatorFactory.Create(consts.ValidatorPrefix+"UserCreate"))  // 定义用户创建接口
users.POST("/edit", validatorFactory.Create(consts.ValidatorPrefix+"UserEdit"))  // 定义用户更新接口
users.DELETE("/destroy", validatorFactory.Create(consts.ValidatorPrefix+"UserDestroy"))  // 定义用户删除接口
↓ ↓ ↓ 
// 其中 validatorFactory.Create(consts.ValidatorPrefix+"UserList") 是从容器中获取一个验证器函数，用于验证用户列表接口的请求参数。
// 请求参数验证器注册的相关代代码文件： app\http\validator\common\register_validator\web_register_validator.go
key = consts.ValidatorPrefix + "UserList"
containers.Set(key, users.List{})
key = consts.ValidatorPrefix + "UserCreate"
containers.Set(key, users.Create{})
key = consts.ValidatorPrefix + "UserEdit"
containers.Set(key, users.Edit{})
key = consts.ValidatorPrefix + "UserDestroy"
containers.Set(key, users.Destroy{})
↓ ↓ ↓ 
请求参数验证器校验语法文件：
app\http\validator\web\users\list.go  // 被注册为 consts.ValidatorPrefix+"UserList"
app\http\validator\web\users\create.go  // 被注册为 consts.ValidatorPrefix+"UserCreate"
app\http\validator\web\users\edit.go  // 被注册为 consts.ValidatorPrefix+"UserEdit"
app\http\validator\web\users\destroy.go  // 被注册为 consts.ValidatorPrefix+"UserDestroy"

↓ ↓ ↓ 
请求参数验证器校验通过后，调用控制器函数：
app\http\controller\web\users_controller.go
↓ ↓ ↓ 
调用控制器函数收集参数，继续调用 model 层的 curd 操作，将数据持久化到数据库中。
app\model\users\users.go   // 负责操作数据库 curd 操作，这里定义了程序操作数据库的sql语句信息，有关数据库的信息请通过 mcp  dbx连接，获取更多详细信息。

// 以上流程是从 http请求——>参数验证器校验——>控制器函数——>model 层的 curd 操作 的顺序介绍的，实际开发时，开发顺序往往倒序的：
首先，通过mcp dbx 连接数据库，具体的数据库名请通过 config/gorm_v2.yml 中的数据库配置确认、获取。
其次，在 model 层创建业务模型 xxxx ，例如：app\model\xxxx\curd.go，编写基本的curd 代码，
最后，编写控制器函数，和model层对接起来，继续将控制器对接到参数验证器，验证器对接到路由定义，即：model 层 -> controller 层 -> validator 层 -> router 层.

```

##  项目骨架集成的数据库表介绍

```database
// 以下表可以通过 mcp dbx 连接数据库(具体数据库请通过 项目根目录/config/gorm_v2.yml 中的数据库配置参数连接) ，查看完整的表字段信息，从而获取更加具体、准确的表功能描述。
// 为了快速开发企业CMS管理系统，本项目集成了企业CMS系统开发所需要的底层通用数据库表，以便支撑上层业务的快速开发。
// 当代码出现疑难杂症，除了代码层面的分析之外，搭配数据库表数据，就可以非常准确地分析、定位、排查、解决问题。

// 以用户为核心功能的数据库表
//1、 tb_users  系统用户表，负责创建需要登录本系统的全部用户信息。
//2、 tb_auth_organization_post  组织结构表，负责创建企业组织机构，建立企业集团、分公司、部门、岗位等组织框架。
//3、 tb_auth_post_members  岗位成员表，通过将用户和组织机构关联起来，为用户绑定岗位关系。
//3、 tb_auth_organization_post_has_data_auth 用户绑定岗位成员表以后，可以设置改岗位管理的组织机构节点，方便业务实现数据权限管控，该功能需要业务开发时，扩展使用。

// 系统菜单为核心的数据库表，存储CMS菜单、菜单与前端页面的跳转地址、以及前端页面拥有的全部按钮、按钮请求的接口信息，方便下一个环节按需分配给组织机构表(tb_auth_organization_post)，这样当用户挂载在某个组织机构下，那么他就拥有了组织节点上分配的菜单、按钮、接口权限。
// 4、tb_auth_system_menu  系统菜单表，CMS系统后台所有菜单、点击菜单时跳转到的前端页面都存储在该表中。
// 5、tb_auth_system_menu_button  系统菜单与前端跳转页面地址建立关系侯，前端页面上有哪些按钮、按钮对应的请求接口数据都存储在该表中。

// 菜单权限、菜单绑定的前端页面元素(按钮、接口)权限已经分配的数据存储表
// 6、tb_auth_post_mount_has_menu   该表记录了某个组织机构节点Id已经分配完成的系统菜单ID，即某个组织机构拥有的菜单权限(前端跳转页面)。
// 7、tb_auth_post_mount_has_menu_button 该表属于tb_auth_post_mount_has_menu的子表，记录了某个组织机构拥有的菜单权限(前端跳转页面)对应到前端页面按钮权限、接口权限。
// 8、tb_auth_casbin_rule  casbin 表存储的是某个组织机构节点拥有的接口api权限，以及不同节点之间的继承关系。

// 工作流审批引擎通用的数据库表，这些表用于驱动流程审批时数据流转，流程审批人意见、操作、审批步骤、以及流程状态记录。
// 9、tb_wf_approve_step_current 当前流程表，所有的流程审批信息——流程审批编号、当前状态、流程最新节点信息、审批人、节点的审批方式等都记录在该表中。
// 10、tb_wf_approve_step_current_join_users  // 当前步骤需要的审批人信息。
// 11、tb_wf_approve_step_current_rela_full_graph 流程审批图，该表的数据来源于流程设计模板表tb_wf_design_info，当流程发起后，会从流程设计模板表中复制一份数据到该表，这样业务审批时，最新的审批流程就可以按照最新的审批模板执行，已经在途的流程仍然会使用旧版本的审批模板，从而实现了一个业务表单支持不同的流程审批版本。
// 12、tb_wf_approve_step_his_mention_mgs 流程审批时，消息抄送/知会人记录表，记录被抄送/知会的用户id是否已经阅读了消息。
// 13、tb_wf_approve_step_history  流程审批历史步骤表，记录某个流程曾经走过的所有审批步骤信息，审批意见、操作人等。
// 14、tb_wf_approve_node_line_status_params 流程审批时，流程图连接线最新状态，都记录在该表中。例如：某个审批人审批通过了某个节点，那么该节点的连接线状态就会从“待审批”变成“已审批”，相关的连接线颜色就会改变。
// 15、tb_wf_design_info 流程审批图(审批模板)存储表，该表存储的是流程审批的节点、审批方式、参与审批的人、不同节点操作时相关的事件（js、sql事件）以及不同节点审批操作按钮的可见性、页面元素的可见性、只读性等控制逻辑。
// 16、tb_wf_no_record 该表按照流程编码(wf_code)，记录审批流程的最新编号，流程编号依次递增。

// 基础数据表
// 17、tb_auth_button_cn_en 系统中前端页面使用的按钮名称全局统一存储，用于与前端页面建立对照关系，这样后端在某个菜单(页面)中就可以看见前端有页面有哪些按钮，分配权限时，直接给相关的组织机构分配页面、按钮权限即可。
 // 18、tb_auth_access_tokens 用户登陆后，会生成一个access_token，用于后续的接口鉴权等。
 // 19、tb_operate_log  业务模块审计操作日志记录表，只有在路由中加载了操作做日志记录中间件，相关的路由访问被访问时才会记录请求参数、操作动作、操作人等信息。
 // 20、tb_province_city 中国省份城市表，基础数据，如果业务需要可以直接引用该表的数据。
```


 ##  项目文档使用规则
 1、优先通过项目本地文档查询项目基本概况，优先阅读本地源代码了解核心。
 2、除了项目概述提到的底层、基础依赖包相关的技术文档之外，本项目在封装以后，也提供了自有的在线文档，该文档主要介绍了，每个被组合的包在本项目中，是如何被使用的。
 请通过 mcp context7查看ginskeleton基线文档:https://www.yuque.com/xiaofensinixidaouxiang/bkfhct、以及ginskeleton-admin2后端文档： https://www.yuque.com/xiaofensinixidaouxiang/qmanaq 。
 3、后端项目提供了本地 mcpserver: gs2-admin-mcp-api（实际名称参见：config/docs_api.yml 中的Mcp.Name配置的名称），可以生成整个项目接口文档，查询路由组、查询路由组相关的前端接口定义模板文件。
 4、此外通过本地 mcpserver：dbx 连接数据库也可以查询项目搭配的数据库表信息,以便深度将代码逻辑和数据库表数据打通，实现代码逻辑嗯哼数据库表数据之间的逻辑一致性,让业务链路完美闭环。
 特别说明：在线文档内容比较多，更多偏重新手使用,注重新开发者上手，实际开发时，优先参考本项目已经集成的模块代码，这样可以快速获得生产级代码开发能力。

  ##  危险行为清单
  1、当用户的业务需求需要修改项目骨架底层基础通用功能代码时，必须谨慎、小心，请检查代码的兼容性，如果某个小需求会导致整个项目骨架通用代码大面积修改，必须明确告知用户风险点，修改底层基础通用代码永远不要列为首选方案。

  ## 新功能开发注意事项
  1、在保证完成用户功能的前提下，轻量级规划、设计架构，不针对未知需求设计各种复杂的架构，适当提供功能扩展性即可，合理控制边界。
  2、尽可能利用框架已集成的功能实现新功能，对于新的需求，功能开发，优先通过——https://pkg.go.dev/ 搜索go功能包，是否有相关的包可以直接利用，避免重复造轮子，避免从底层、从0开始实现。

## 关于项目技能文件(SKILL.md)说明  
如果涉及到具体业务的接口功能开发、追溯、链路分析等，请参考 [SKILL](./.trae/skills/后端api新接口开发-api接口调用链追踪/SKILL.md) 文件中的说明。

## 工作流设计器
本部分主要面向开发人员，更多需要开发者设计工作流审批模板，工作流设计器前、后端逻辑比较紧凑，或者说耦合度比较高，开发人员进行工作流审批模板设计时，需要仔细阅读相关文档：
- [工作流设计器](./docs-api/wf/wf-design-list.md) 
