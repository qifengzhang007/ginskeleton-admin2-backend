# gin-skeleton-admin2 接口文档（web 入口）

> 推荐使用浏览器打开同目录下的 [index.html](index.html) 阅读（左侧树形导航，阅读体验更好）。

项目简介：gin-skeleton-admin2 企业项目(CMS管理系统、企业门户网站等)开发骨架的后端api接口部分

MCP 名称：gs2-admin-mcp-api  
数据生成时间：2026-12-18 10:47:48

## 0、项目介绍

> 本章内容来自 docs-api/web/project-intro.md（手动维护，重新生成时不会被覆盖）

# 项目介绍

- GinSkeleton-Admin2-Backend 接口文档由  gs2-admin-mcp-api 生成，当前文件主要用于介绍的基本信息、以及接口的使用方式，注意事项等.
- 2、当前文件不会二次覆盖，因此个性化的内容请手动在这里编辑。

## 基本信息

- 项目名称：GinSkeleton-Admin2-Backend
- 项目版本：v2.3.xx
- 最近更新：2026-12-17

## 接口主要分为鉴权类和非鉴权类

### 鉴权类接口都需要在请求头中添加 Authorization 字段，值为 Bearer + 令牌 。
> 文档中后续涉及到需要鉴权的接口，都按照如下格式提交header参数. 

- 1、例如用户列表查询： /admin/users/list 。  

GET，/admin/users/list   。
Header 头中 Authorization 字段值格式：Bearer+(空格)+(token), 这个是行业标准。

| 参数字段 | 参数属性 | 类型 | 说明 | 默认值 |
| --- | --- | --- | --- | --- |
| Authorization | Headers | string | 必填 | Bearer eyJhbG... |
| Accept | Headers | string | 其他参数示例 | application/json |




## 一、接口授权说明

### 1.1 获取验证码

GET /captcha/  返回验证码 id 与图片地址，登录前必须先获取。

### 1.2 登录获取 token

POST /admin/users/login  表单：captcha_id、captcha_value、user_name、pass

### 1.3 请求携带 token

Header  Authorization: Bearer <token>，有效期 28800 秒

### 1.4 刷新 token

POST /admin/users/refreshtoken，过期后 86400 秒内可用旧 token 换新 token

### 1.5 接口权限

按用户所属组织机构节点 + 接口路径 + 请求方式校验（casbin），无权限返回 HTTP 405。

### 1.6 统一响应格式与错误码

`{"code":200,"msg":"Success","data":{}}`；200 成功、401 token 失效、405 无接口权限、400 参数校验失败。

## 1、root 

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| GET | GET | / |  | [查看](root.md#get-) |
| 处理静态资源 | GET | /public/*filepath |  | [查看](root.md#get-public-*filepath) |
| 创建一个调试路由 - 测试定时任务-提交流畅审批中的定时节点 | GET | /debug |  | [查看](root.md#get-debug) |

## 2、captcha 验证码路由

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 验证码业务，该业务无需专门校验参数，所以可以直接调用控制器 | GET | /captcha/ |  | [查看](captcha.md#get-captcha) |
| :captcha_id | GET | /captcha/:captcha_id |  | [查看](captcha.md#get-captcha--captcha_id) |
| :captcha_value | GET | /captcha/:captcha_id/:captcha_value |  | [查看](captcha.md#get-captcha--captcha_id--captcha_value) |

## 3、admin 创建一个后端接口路由组

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 创建一个websocket,如果ws需要账号密码登录才能使用，就写在需要鉴权的分组，这里暂定是开放式… | GET | /admin/ws |  | [查看](admin.md#get-admin-ws) |

## 4、users 用户组路由

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 用户登录路由 | POST | /admin/users/login |  | [查看](users.md#post-admin-users-login) |
| 刷新token，当过期的token在允许失效的延长时间范围内，用旧token换取新token | POST | /admin/users/refreshtoken |  | [查看](users.md#post-admin-users-refreshtoken) |
| 查询用户列表 | GET | /admin/users/list |  | [查看](users.md#get-admin-users-list) |
| 新增 + 开启操作审计日志 | POST | /admin/users/create |  | [查看](users.md#post-admin-users-create) |
| 更新 + 开启操作审计日志 | POST | /admin/users/edit |  | [查看](users.md#post-admin-users-edit) |
| 删除 + 开启操作审计日志 | POST | /admin/users/destroy |  | [查看](users.md#post-admin-users-destroy) |
| 用户获取动态菜单 | GET | /admin/users/info |  | [查看](users.md#get-admin-users-info) |
| 获取个人信息，每个用户获取属于自己的账号信息 | GET | /admin/users/personal_info |  | [查看](users.md#get-admin-users-personal_info) |
| 编辑个人信息 | POST | /admin/users/personal_edit |  | [查看](users.md#post-admin-users-personal_edit) |
| 用户获取视图页面拥有的权限按钮 | GET | /admin/users/has_view_button_list |  | [查看](users.md#get-admin-users-has_view_button_list) |

## 5、thrid_report_url 第三方外部报表请求的地址-鉴权校验路由

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 凡是能通过token校验+报表请求地址校验的，说明用户有权限访问该报表 | POST | /admin/thrid_report_url/is_allow_visitor |  | [查看](thrid_report_url.md#post-admin-thrid_report_url-is_allow_visitor) |

## 6、upload 文件上传公共路由

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 上传文件 | POST | /admin/upload/files |  | [查看](upload.md#post-admin-upload-files) |

## 7、organization 组织机构、岗位

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 根据fid查询组织机构、岗位列表 | GET | /admin/organization/get_by_fid |  | [查看](organization.md#get-admin-organization-get_by_fid) |
| 根据组织机构名称查询组织机构列表 | GET | /admin/organization/get_org_list_by_names |  | [查看](organization.md#get-admin-organization-get_org_list_by_names) |
| 查询组织机构、岗位列表 | GET | /admin/organization/list |  | [查看](organization.md#get-admin-organization-list) |
| 新增组织机构、岗位 | POST | /admin/organization/create |  | [查看](organization.md#post-admin-organization-create) |
| 更新组织机构、岗位 | POST | /admin/organization/edit |  | [查看](organization.md#post-admin-organization-edit) |
| 删除组织机构、岗位 | POST | /admin/organization/destroy |  | [查看](organization.md#post-admin-organization-destroy) |

## 8、post_members 岗位成员

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 查询岗位成员列表 | GET | /admin/post_members/list |  | [查看](post_members.md#get-admin-post_members-list) |
| 新增岗位成员 | POST | /admin/post_members/create |  | [查看](post_members.md#post-admin-post_members-create) |
| 更新岗位成员 | POST | /admin/post_members/edit |  | [查看](post_members.md#post-admin-post_members-edit) |
| 删除岗位成员 | POST | /admin/post_members/destroy |  | [查看](post_members.md#post-admin-post_members-destroy) |
| 查询岗位扩展的数据权限节点 | GET | /admin/post_members/extra_org_list |  | [查看](post_members.md#get-admin-post_members-extra_org_list) |

## 9、button_cn_en 按钮公共模块

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 查询按钮公共模块列表 | GET | /admin/button_cn_en/list |  | [查看](button_cn_en.md#get-admin-button_cn_en-list) |

## 10、system_menu 系统菜单

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 根据fid查询系统菜单列表 | GET | /admin/system_menu/get_by_fid |  | [查看](system_menu.md#get-admin-system_menu-get_by_fid) |
| 查询系统菜单列表 | GET | /admin/system_menu/list |  | [查看](system_menu.md#get-admin-system_menu-list) |
| 新增系统菜单 | POST | /admin/system_menu/create |  | [查看](system_menu.md#post-admin-system_menu-create) |
| 更新系统菜单 | POST | /admin/system_menu/edit |  | [查看](system_menu.md#post-admin-system_menu-edit) |
| 删除系统菜单 | POST | /admin/system_menu/destroy |  | [查看](system_menu.md#post-admin-system_menu-destroy) |
| 系统菜单拥有的待分配所有权限按钮 | GET | /admin/system_menu/mount_auth_button |  | [查看](system_menu.md#get-admin-system_menu-mount_auth_button) |
| 为部门、岗位分配菜单、按钮权限 | POST | /admin/system_menu/assgin_to_org |  | [查看](system_menu.md#post-admin-system_menu-assgin_to_org) |
| 删除已分配给部门岗位的系统菜单、按钮 | POST | /admin/system_menu/del_auth_from_org |  | [查看](system_menu.md#post-admin-system_menu-del_auth_from_org) |
| 待分配系统菜单、按钮属性列表 | GET | /admin/system_menu/all_list |  | [查看](system_menu.md#get-admin-system_menu-all_list) |
| 已分配给部门、岗位的菜单、按钮 | GET | /admin/system_menu/assgined_list |  | [查看](system_menu.md#get-admin-system_menu-assgined_list) |

## 11、auth_analysis 权限分析

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 查询用户拥有的岗位列表 | GET | /admin/auth_analysis/user_list_with_post |  | [查看](auth_analysis.md#get-admin-auth_analysis-user_list_with_post) |
| 查询用户已分配的权限列表 | GET | /admin/auth_analysis/has_auth_list |  | [查看](auth_analysis.md#get-admin-auth_analysis-has_auth_list) |
| 查询用户垂直岗位名称 | GET | /admin/auth_analysis/user_with_vertical_post_name |  | [查看](auth_analysis.md#get-admin-auth_analysis-user_with_vertical_post_name) |
| 模拟其他用户登录 | POST | /admin/auth_analysis/moc_other_user |  | [查看](auth_analysis.md#post-admin-auth_analysis-moc_other_user) |

## 12、button 按钮模块

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 查询 | GET | /admin/button/list |  | [查看](button.md#get-admin-button-list) |
| 新增 | POST | /admin/button/create |  | [查看](button.md#post-admin-button-create) |
| 更新 | POST | /admin/button/edit |  | [查看](button.md#post-admin-button-edit) |
| 删除 | POST | /admin/button/destroy |  | [查看](button.md#post-admin-button-destroy) |

## 13、province_city 省份城市

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 查询 | GET | /admin/province_city/list |  | [查看](province_city.md#get-admin-province_city-list) |
| 新增 | POST | /admin/province_city/create |  | [查看](province_city.md#post-admin-province_city-create) |
| 更新 | POST | /admin/province_city/edit |  | [查看](province_city.md#post-admin-province_city-edit) |
| 删除 | POST | /admin/province_city/destroy |  | [查看](province_city.md#post-admin-province_city-destroy) |
| 根据id查询子级数据 | GET | /admin/province_city/get_sublist |  | [查看](province_city.md#get-admin-province_city-get_sublist) |

## 14、index_wait_hand_msg_exclude_users 流程待办消息-首页展示时需要排除的人员

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 查询 | GET | /admin/index_wait_hand_msg_exclude_users/list |  | [查看](index_wait_hand_msg_exclude_users.md#get-admin-index_wait_hand_msg_exclude_users-list) |
| 新增 + 开启操作审计日志 | POST | /admin/index_wait_hand_msg_exclude_users/create |  | [查看](index_wait_hand_msg_exclude_users.md#post-admin-index_wait_hand_msg_exclude_users-create) |
| 更新 + 开启操作审计日志 | POST | /admin/index_wait_hand_msg_exclude_users/edit |  | [查看](index_wait_hand_msg_exclude_users.md#post-admin-index_wait_hand_msg_exclude_users-edit) |
| 删除 + 开启操作审计日志 | POST | /admin/index_wait_hand_msg_exclude_users/destroy |  | [查看](index_wait_hand_msg_exclude_users.md#post-admin-index_wait_hand_msg_exclude_users-destroy) |

## 15、operate_log 操作审计日志

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 查询（支持关键词模糊匹配：用户账号、url、form、body 参数） | GET | /admin/operate_log/list |  | [查看](operate_log.md#get-admin-operate_log-list) |

## 16、wf_design 工作流模板设计 - 相关的路由

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 查询单条工作流模板设计详情 | GET | /admin/wf_design/get_one |  | [查看](wf_design.md#get-admin-wf_design-get_one) |
| 查询工作流模板设计列表 | GET | /admin/wf_design/list |  | [查看](wf_design.md#get-admin-wf_design-list) |
| 新增工作流模板设计 | POST | /admin/wf_design/create |  | [查看](wf_design.md#post-admin-wf_design-create) |
| 更新工作流模板设计 | POST | /admin/wf_design/edit |  | [查看](wf_design.md#post-admin-wf_design-edit) |
| 删除工作流模板设计 | POST | /admin/wf_design/destroy |  | [查看](wf_design.md#post-admin-wf_design-destroy) |

## 17、wf_approve 工作流审批操作

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 查询工作流当前步骤信息 | GET | /admin/wf_approve/get_cur_step_info |  | [查看](wf_approve.md#get-admin-wf_approve-get_cur_step_info) |
| 处理工作流操作动作(正常的提交、退回到上一步等) | POST | /admin/wf_approve/handler_action |  | [查看](wf_approve.md#post-admin-wf_approve-handler_action) |
| 保存当前步骤审批信息 | POST | /admin/wf_approve/save_current_step |  | [查看](wf_approve.md#post-admin-wf_approve-save_current_step) |
| 撤回 + 退回到开始节点 | POST | /admin/wf_approve/recall_backtostart |  | [查看](wf_approve.md#post-admin-wf_approve-recall_backtostart) |
| 提交时支持 加签（前置） | POST | /admin/wf_approve/cur_step_add_approve_user |  | [查看](wf_approve.md#post-admin-wf_approve-cur_step_add_approve_user) |
| 工作流完成 - 抄送流程 | POST | /admin/wf_approve/wf_finish_notify |  | [查看](wf_approve.md#post-admin-wf_approve-wf_finish_notify) |
| 阅读流程（将知会/抄送消息全部置为已读） - 将该流程编号下属于当前用户的知会消息全部置为已读(只需… | POST | /admin/wf_approve/read_mention_msg |  | [查看](wf_approve.md#post-admin-wf_approve-read_mention_msg) |
| 中止流程 | POST | /admin/wf_approve/wf_abort |  | [查看](wf_approve.md#post-admin-wf_approve-wf_abort) |
| 流程干预 - 根据流程审批编号查询该流程可以被干预的所有审批节点 | GET | /admin/wf_approve/intervention_steps |  | [查看](wf_approve.md#get-admin-wf_approve-intervention_steps) |
| 流程干预 - 根据前端选中步骤的id查询该步骤的审批人信息 | GET | /admin/wf_approve/intervention_step_join_users |  | [查看](wf_approve.md#get-admin-wf_approve-intervention_step_join_users) |
| 流程干预 - 干预确认(参数使用json方式一次性提交) | POST | /admin/wf_approve/intervention_confirm |  | [查看](wf_approve.md#post-admin-wf_approve-intervention_confirm) |
| 删除流程 | POST | /admin/wf_approve/wf_destroy |  | [查看](wf_approve.md#post-admin-wf_approve-wf_destroy) |

## 18、wf_manage 工作流管理

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 查询工作流管理列表 | GET | /admin/wf_manage/list |  | [查看](wf_manage.md#get-admin-wf_manage-list) |
| 查询我的待办列表 | GET | /admin/wf_manage/my_wait_list |  | [查看](wf_manage.md#get-admin-wf_manage-my_wait_list) |
| 根据业务表单编码 + id 查询被审批的不同业务表的单条数据 | GET | /admin/wf_manage/get_business_one_item |  | [查看](wf_manage.md#get-admin-wf_manage-get_business_one_item) |

## 19、leave_request 请假业务审批表单

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 查询 | GET | /admin/leave_request/list |  | [查看](leave_request.md#get-admin-leave_request-list) |
| 新增 | POST | /admin/leave_request/create |  | [查看](leave_request.md#post-admin-leave_request-create) |
| 更新 | POST | /admin/leave_request/edit |  | [查看](leave_request.md#post-admin-leave_request-edit) |
| 删除 | POST | /admin/leave_request/destroy |  | [查看](leave_request.md#post-admin-leave_request-destroy) |

## 20、purchase_contract 采购合同（主表+明细子表） - 业务审批表单

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 查询采购合同列表 | GET | /admin/purchase_contract/list |  | [查看](purchase_contract.md#get-admin-purchase_contract-list) |
| 新增 + 开启操作审计日志 | POST | /admin/purchase_contract/create |  | [查看](purchase_contract.md#post-admin-purchase_contract-create) |
| 更新 + 开启操作审计日志 | POST | /admin/purchase_contract/edit |  | [查看](purchase_contract.md#post-admin-purchase_contract-edit) |
| 批量删除 + 开启操作审计日志 | POST | /admin/purchase_contract/destroy |  | [查看](purchase_contract.md#post-admin-purchase_contract-destroy) |
| 根据主表id查询明细子表数据 | GET | /admin/purchase_contract/children_list |  | [查看](purchase_contract.md#get-admin-purchase_contract-children_list) |

## 出参含义待补充清单

| 接口 | 字段 |
| --- | --- |
| /admin/users/list | data.data.avatar |
| /admin/users/list | data.data.fr_auth_organization_post_id |
| /admin/users/list | data.data.last_login_ip |
| /admin/users/list | data.data.login_times |
| /admin/users/list | data.data.organization_post_name |
| /admin/users/list | data.data.pass |
| /admin/users/list | data.data.wf_pre_proxy_user_id |
| /admin/users/list | data.data.wf_priority |
| /admin/users/list | data.data.wf_proxy_user_id |
| /admin/users/list | data.data.wf_proxy_user_name |
| /admin/users/info | data.avatar |
| /admin/users/info | data.fr_auth_organization_post_id |
| /admin/users/info | data.last_login_ip |
| /admin/users/info | data.login_times |
| /admin/users/info | data.menus |
| /admin/users/info | data.menus.children |
| /admin/users/info | data.menus.component |
| /admin/users/info | data.menus.fid |
| /admin/users/info | data.menus.has_sub_node |
| /admin/users/info | data.menus.icon |
| /admin/users/info | data.menus.is_leaf |
| /admin/users/info | data.menus.is_out_page |
| /admin/users/info | data.menus.name |
| /admin/users/info | data.menus.node_level |
| /admin/users/info | data.menus.path |
| /admin/users/info | data.menus.title |
| /admin/users/info | data.menus.children.children |
| /admin/users/info | data.menus.children.component |
| /admin/users/info | data.menus.children.fid |
| /admin/users/info | data.menus.children.has_sub_node |
| /admin/users/info | data.menus.children.icon |
| /admin/users/info | data.menus.children.is_leaf |
| /admin/users/info | data.menus.children.is_out_page |
| /admin/users/info | data.menus.children.name |
| /admin/users/info | data.menus.children.node_level |
| /admin/users/info | data.menus.children.path |
| /admin/users/info | data.menus.children.title |
| /admin/users/info | data.organization_post_name |
| /admin/users/info | data.pass |
| /admin/users/info | data.wf_pre_proxy_user_id |
| /admin/users/info | data.wf_priority |
| /admin/users/info | data.wf_proxy_user_id |
| /admin/users/info | data.wf_proxy_user_name |
| /admin/users/personal_info | data.avatar |
| /admin/users/personal_info | data.fr_auth_organization_post_id |
| /admin/users/personal_info | data.last_login_ip |
| /admin/users/personal_info | data.login_times |
| /admin/users/personal_info | data.organization_post_name |
| /admin/users/personal_info | data.pass |
| /admin/users/personal_info | data.wf_pre_proxy_user_id |
| /admin/users/personal_info | data.wf_priority |
| /admin/users/personal_info | data.wf_proxy_user_id |
| /admin/users/personal_info | data.wf_proxy_user_name |
| /admin/organization/get_by_fid | data.children |
| /admin/organization/get_by_fid | data.fid |
| /admin/organization/get_by_fid | data.is_leaf |
| /admin/organization/get_by_fid | data.path_info |
| /admin/organization/get_by_fid | data.title |
| /admin/organization/get_org_list_by_names | data.data.children |
| /admin/organization/get_org_list_by_names | data.data.children.children |
| /admin/organization/get_org_list_by_names | data.data.children.children.children |
| /admin/organization/get_org_list_by_names | data.data.children.children.fid |
| /admin/organization/get_org_list_by_names | data.data.children.children.is_leaf |
| /admin/organization/get_org_list_by_names | data.data.children.children.path_info |
| /admin/organization/get_org_list_by_names | data.data.children.children.title |
| /admin/organization/get_org_list_by_names | data.data.children.fid |
| /admin/organization/get_org_list_by_names | data.data.children.is_leaf |
| /admin/organization/get_org_list_by_names | data.data.children.path_info |
| /admin/organization/get_org_list_by_names | data.data.children.title |
| /admin/organization/get_org_list_by_names | data.data.fid |
| /admin/organization/get_org_list_by_names | data.data.is_leaf |
| /admin/organization/get_org_list_by_names | data.data.path_info |
| /admin/organization/get_org_list_by_names | data.data.title |
| /admin/organization/get_org_list_by_names | data.org_ids |
| /admin/organization/list | data.data.fid |
| /admin/organization/list | data.data.path_info |
| /admin/organization/list | data.data.title |
| /admin/button_cn_en/list | data.data.allow_method |
| /admin/button_cn_en/list | data.data.cn_name |
| /admin/button_cn_en/list | data.data.color |
| /admin/button_cn_en/list | data.data.en_name |
| /admin/system_menu/get_by_fid | data.children |
| /admin/system_menu/get_by_fid | data.component |
| /admin/system_menu/get_by_fid | data.fid |
| /admin/system_menu/get_by_fid | data.has_sub_node |
| /admin/system_menu/get_by_fid | data.icon |
| /admin/system_menu/get_by_fid | data.is_leaf |
| /admin/system_menu/get_by_fid | data.is_out_page |
| /admin/system_menu/get_by_fid | data.name |
| /admin/system_menu/get_by_fid | data.node_level |
| /admin/system_menu/get_by_fid | data.path |
| /admin/system_menu/get_by_fid | data.title |
| /admin/system_menu/list | data.data.button_list |
| /admin/system_menu/list | data.data.component |
| /admin/system_menu/list | data.data.fid |
| /admin/system_menu/list | data.data.icon |
| /admin/system_menu/list | data.data.is_out_page |
| /admin/system_menu/list | data.data.loading |
| /admin/system_menu/list | data.data.name |
| /admin/system_menu/list | data.data.node_level |
| /admin/system_menu/list | data.data.path |
| /admin/system_menu/list | data.data.sort |
| /admin/system_menu/list | data.data.title |
| /admin/system_menu/all_list | data.data.auto_key |
| /admin/system_menu/all_list | data.data.children |
| /admin/system_menu/all_list | data.data.expand |
| /admin/system_menu/all_list | data.data.node_type |
| /admin/system_menu/all_list | data.data.sort |
| /admin/system_menu/all_list | data.data.system_menu_button_id |
| /admin/system_menu/all_list | data.data.system_menu_fid |
| /admin/system_menu/all_list | data.data.title |
| /admin/system_menu/all_list | data.counts |
| /admin/system_menu/assgined_list | data.data.auth_post_mount_has_menu_id |
| /admin/system_menu/assgined_list | data.data.auto_key |
| /admin/system_menu/assgined_list | data.data.children |
| /admin/system_menu/assgined_list | data.data.children.auth_post_mount_has_menu_id |
| /admin/system_menu/assgined_list | data.data.children.auto_key |
| /admin/system_menu/assgined_list | data.data.children.children |
| /admin/system_menu/assgined_list | data.data.children.children.auth_post_mount_has_menu_id |
| /admin/system_menu/assgined_list | data.data.children.children.auto_key |
| /admin/system_menu/assgined_list | data.data.children.children.children |
| /admin/system_menu/assgined_list | data.data.children.children.expand |
| /admin/system_menu/assgined_list | data.data.children.children.node_type |
| /admin/system_menu/assgined_list | data.data.children.children.org_post_id |
| /admin/system_menu/assgined_list | data.data.children.children.system_menu_button_id |
| /admin/system_menu/assgined_list | data.data.children.children.system_menu_fid |
| /admin/system_menu/assgined_list | data.data.children.children.title |
| /admin/system_menu/assgined_list | data.data.children.expand |
| /admin/system_menu/assgined_list | data.data.children.node_type |
| /admin/system_menu/assgined_list | data.data.children.org_post_id |
| /admin/system_menu/assgined_list | data.data.children.system_menu_button_id |
| /admin/system_menu/assgined_list | data.data.children.system_menu_fid |
| /admin/system_menu/assgined_list | data.data.children.title |
| /admin/system_menu/assgined_list | data.data.expand |
| /admin/system_menu/assgined_list | data.data.node_type |
| /admin/system_menu/assgined_list | data.data.org_post_id |
| /admin/system_menu/assgined_list | data.data.system_menu_button_id |
| /admin/system_menu/assgined_list | data.data.system_menu_fid |
| /admin/system_menu/assgined_list | data.data.title |
| /admin/system_menu/assgined_list | data.counts |
| /admin/auth_analysis/user_list_with_post | data.data.post_name |
| /admin/auth_analysis/has_auth_list | data.children |
| /admin/auth_analysis/has_auth_list | data.children.children |
| /admin/auth_analysis/has_auth_list | data.children.children.children |
| /admin/auth_analysis/has_auth_list | data.children.children.children.children |
| /admin/auth_analysis/has_auth_list | data.children.children.children.children.children |
| /admin/auth_analysis/has_auth_list | data.children.children.children.children.children.children |
| /admin/auth_analysis/has_auth_list | data.children.children.children.children.children.expand |
| /admin/auth_analysis/has_auth_list | data.children.children.children.children.children.node_type |
| /admin/auth_analysis/has_auth_list | data.children.children.children.children.children.org_fid |
| /admin/auth_analysis/has_auth_list | data.children.children.children.children.children.title |
| /admin/auth_analysis/has_auth_list | data.children.children.children.children.expand |
| /admin/auth_analysis/has_auth_list | data.children.children.children.children.node_type |
| /admin/auth_analysis/has_auth_list | data.children.children.children.children.org_fid |
| /admin/auth_analysis/has_auth_list | data.children.children.children.children.title |
| /admin/auth_analysis/has_auth_list | data.children.children.children.expand |
| /admin/auth_analysis/has_auth_list | data.children.children.children.node_type |
| /admin/auth_analysis/has_auth_list | data.children.children.children.org_fid |
| /admin/auth_analysis/has_auth_list | data.children.children.children.title |
| /admin/auth_analysis/has_auth_list | data.children.children.expand |
| /admin/auth_analysis/has_auth_list | data.children.children.node_type |
| /admin/auth_analysis/has_auth_list | data.children.children.org_fid |
| /admin/auth_analysis/has_auth_list | data.children.children.title |
| /admin/auth_analysis/has_auth_list | data.children.expand |
| /admin/auth_analysis/has_auth_list | data.children.node_type |
| /admin/auth_analysis/has_auth_list | data.children.org_fid |
| /admin/auth_analysis/has_auth_list | data.children.title |
| /admin/auth_analysis/has_auth_list | data.expand |
| /admin/auth_analysis/has_auth_list | data.node_type |
| /admin/auth_analysis/has_auth_list | data.org_fid |
| /admin/auth_analysis/has_auth_list | data.title |
| /admin/auth_analysis/user_with_vertical_post_name | data.data.user_id |
| /admin/auth_analysis/user_with_vertical_post_name | data.data.vertical_post |
| /admin/auth_analysis/user_with_vertical_post_name | data.data.vertical_post_id |
| /admin/button/list | data.data.allow_method |
| /admin/button/list | data.data.cn_name |
| /admin/button/list | data.data.color |
| /admin/button/list | data.data.en_name |
| /admin/province_city/list | data.data.fid |
| /admin/province_city/list | data.data.name |
| /admin/province_city/list | data.data.node_level |
| /admin/province_city/list | data.data.sort |
| /admin/province_city/get_sublist | data.children |
| /admin/province_city/get_sublist | data.fid |
| /admin/province_city/get_sublist | data.is_leaf |
| /admin/province_city/get_sublist | data.loading |
| /admin/province_city/get_sublist | data.node_level |
| /admin/province_city/get_sublist | data.selected |
| /admin/province_city/get_sublist | data.sort |
| /admin/province_city/get_sublist | data.title |
| /admin/index_wait_hand_msg_exclude_users/list | data.data.fk_users_id_exclude |
| /admin/operate_log/list | data.data.body_params |
| /admin/operate_log/list | data.data.http_status |
| /admin/operate_log/list | data.data.ip |
| /admin/operate_log/list | data.data.method |
| /admin/operate_log/list | data.data.path |
| /admin/operate_log/list | data.data.query_params |
| /admin/operate_log/list | data.data.user_agent |
| /admin/operate_log/list | data.data.user_id |
| /admin/wf_design/list | data.data.fk_add_user_id |
| /admin/wf_design/list | data.data.fk_add_user_name |
| /admin/wf_design/list | data.data.page_code |
| /admin/wf_design/list | data.data.page_name |
| /admin/wf_design/list | data.data.wf_name |
| /admin/wf_design/list | data.data.wf_no |
| /admin/wf_design/list | data.data.wf_version |
| /admin/wf_manage/my_wait_list | data.data.approve_method |
| /admin/wf_manage/my_wait_list | data.data.form_id_uuid |
| /admin/wf_manage/my_wait_list | data.data.page_code |
| /admin/wf_manage/my_wait_list | data.data.wf_approve_no |
| /admin/wf_manage/my_wait_list | data.data.wf_cur_node_title |
| /admin/wf_manage/my_wait_list | data.data.wf_handler_flag |
| /admin/wf_manage/my_wait_list | data.data.wf_handler_flag_name |
| /admin/wf_manage/my_wait_list | data.data.wf_name |
| /admin/wf_manage/my_wait_list | data.data.wf_node_type |
| /admin/wf_manage/my_wait_list | data.data.wf_sub_title |
| /admin/wf_manage/my_wait_list | data.data.wf_title |
| /admin/wf_manage/my_wait_list | data.data.wf_version |
