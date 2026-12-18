# users 用户组路由

<a id="post-admin-users-login"></a>
### 接口名称：用户登录路由
POST  /admin/users/login
鉴权：无需 token（需要图形验证码校验）

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_name | string | form-data | 否 |  |  |
| pass | string | form-data | 是 | 示例内容 |  |

入参示例（form-data）：

```json
{
  "pass": "示例内容",
  "user_name": ""
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

<a id="post-admin-users-refreshtoken"></a>
### 接口名称：刷新token，当过期的token在允许失效的延长时间范围内，用旧token换取新token
POST  /admin/users/refreshtoken
鉴权：无需 token

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| token | string | form-data | 是 | 示例内容 |  |

入参示例（form-data）：

```json
{
  "token": "示例内容"
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

<a id="get-admin-users-list"></a>
### 接口名称：查询用户列表
GET  /admin/users/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_name | string | query | 否 |  |  |
| org_name | string | query | 否 |  |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "org_name": "",
  "page": 1,
  "user_name": ""
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "data": [
      {
        "avatar": "/public/storage/uploaded/2021_03/d023d70fff24d7bb237d27cc7c00c11f.png",  // （待补充）
        "created_at": "2021-03-19 00:07:15",  // 创建时间
        "fr_auth_organization_post_id": 35,  // （待补充）
        "id": 1,  // 主键ID
        "last_login_ip": "",  // （待补充）
        "login_times": 62,  // （待补充）
        "organization_post_name": "信息化中心",  // （待补充）
        "pass": "",  // （待补充）
        "phone": "158xxxxx929",  // 手机号
        "real_name": "管理员",  // 真实姓名
        "remark": "管理员账号--",  // 备注
        "status": 1,  // 状态
        "updated_at": "2026-09-17 13:35:06",  // 更新时间
        "user_name": "admin",  // 用户账号
        "wf_pre_proxy_user_id": 0,  // （待补充）
        "wf_priority": 5,  // （待补充）
        "wf_proxy_user_id": 0,  // （待补充）
        "wf_proxy_user_name": "",  // （待补充）
      }
    ]  // 业务数据
    "count": 4,  // 总条数
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

<a id="post-admin-users-create"></a>
### 接口名称：新增 + 开启操作审计日志
POST  /admin/users/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例
审计日志：开启（自动记录操作人、请求参数等）

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_name | string | form-data | 是 | 示例内容 |  |
| pass | string | form-data | 是 | 示例内容 |  |
| real_name | string | form-data | 是 | 示例内容 |  |
| avatar | string | form-data | 否 |  |  |
| phone | string | form-data | 否 |  |  |
| status | int | form-data | 是 | 1 |  |
| wf_priority | int | form-data | 是 | 1 |  |
| wf_pre_proxy_user_id | int | form-data | 否 | 0 |  |
| wf_proxy_user_id | int | form-data | 否 | 0 |  |
| fr_auth_organization_post_id | int | form-data | 否 | 0 |  |
| remark | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "avatar": "",
  "fr_auth_organization_post_id": 0,
  "pass": "示例内容",
  "phone": "",
  "real_name": "示例内容",
  "remark": "",
  "status": 1,
  "user_name": "示例内容",
  "wf_pre_proxy_user_id": 0,
  "wf_priority": 1,
  "wf_proxy_user_id": 0
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

<a id="post-admin-users-edit"></a>
### 接口名称：更新 + 开启操作审计日志
POST  /admin/users/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例
审计日志：开启（自动记录操作人、请求参数等）

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_name | string | form-data | 是 | 示例内容 |  |
| pass | string | form-data | 是 | 示例内容 |  |
| real_name | string | form-data | 是 | 示例内容 |  |
| avatar | string | form-data | 否 |  |  |
| phone | string | form-data | 否 |  |  |
| status | int | form-data | 是 | 1 |  |
| wf_priority | int | form-data | 是 | 1 |  |
| wf_pre_proxy_user_id | int | form-data | 否 | 0 |  |
| wf_proxy_user_id | int | form-data | 否 | 0 |  |
| fr_auth_organization_post_id | int | form-data | 否 | 0 |  |
| remark | string | form-data | 否 |  |  |
| id | float64 | form-data | 是 | 1 |  |

入参示例（form-data）：

```json
{
  "avatar": "",
  "fr_auth_organization_post_id": 0,
  "id": 1,
  "pass": "示例内容",
  "phone": "",
  "real_name": "示例内容",
  "remark": "",
  "status": 1,
  "user_name": "示例内容",
  "wf_pre_proxy_user_id": 0,
  "wf_priority": 1,
  "wf_proxy_user_id": 0
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

<a id="post-admin-users-destroy"></a>
### 接口名称：删除 + 开启操作审计日志
POST  /admin/users/destroy
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例
审计日志：开启（自动记录操作人、请求参数等）

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| id | float64 | form-data | 是 | 1 |  |

入参示例（form-data）：

```json
{
  "id": 1
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

<a id="get-admin-users-info"></a>
### 接口名称：用户获取动态菜单
GET  /admin/users/info
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

无参数验证器（直接调用控制器，无表单参数定义）

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "avatar": "/public/storage/uploaded/2021_03/d023d70fff24d7bb237d27cc7c00c11f.png",  // （待补充）
    "created_at": "2021-03-19 00:07:15",  // 创建时间
    "fr_auth_organization_post_id": 35,  // （待补充）
    "id": 1,  // 主键ID
    "last_login_ip": "",  // （待补充）
    "login_times": 62,  // （待补充）
    "menus": [
      {
        "children": [
        ]  // （待补充）
        "component": "views/home/index.vue",  // （待补充）
        "fid": 0,  // （待补充）
        "has_sub_node": 0,  // （待补充）
        "icon": "HomeFilled",  // （待补充）
        "id": 53,  // 主键ID
        "is_leaf": false,  // （待补充）
        "is_out_page": 0,  // （待补充）
        "name": "dynamic_index",  // （待补充）
        "node_level": 1,  // （待补充）
        "path": "dynamic_index",  // （待补充）
        "title": "动态首页",  // （待补充）
      }
      {
        "children": [
          {
            "children": [
            ]  // （待补充）
            "component": "views/system-setting/sys_menu.vue",  // （待补充）
            "fid": 2,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 3,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "system_menu",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "system_menu",  // （待补充）
            "title": "系统菜单",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "component": "views/system-setting/organization.vue",  // （待补充）
            "fid": 2,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 4,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "organization",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "organization",  // （待补充）
            "title": "组织机构",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "component": "views/system-setting/org_members.vue",  // （待补充）
            "fid": 2,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 5,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "post_members",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "post_members",  // （待补充）
            "title": "岗位成员",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "component": "views/system-setting/user.vue",  // （待补充）
            "fid": 2,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 6,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "user",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "user",  // （待补充）
            "title": "用户管理",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "component": "views/system-setting/button_cn_en.vue",  // （待补充）
            "fid": 2,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 10,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "button_cn_en",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "button_cn_en",  // （待补充）
            "title": "按钮设置",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "component": "views/system-setting/auth_assignment.vue",  // （待补充）
            "fid": 2,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 7,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "org_post_auth_assignment",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "org_post_auth_assignment",  // （待补充）
            "title": "权限分配",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "component": "views/system-setting/auth_analysis.vue",  // （待补充）
            "fid": 2,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 8,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "org_post_auth_analysis",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "org_post_auth_analysis",  // （待补充）
            "title": "权限分析",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "component": "views/system-setting/operate_log.vue",  // （待补充）
            "fid": 2,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 63,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "operate_log",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "operate_log",  // （待补充）
            "title": "审计操作",  // （待补充）
          }
        ]  // （待补充）
        "component": "",  // （待补充）
        "fid": 0,  // （待补充）
        "has_sub_node": 1,  // （待补充）
        "icon": "Setting",  // （待补充）
        "id": 2,  // 主键ID
        "is_leaf": false,  // （待补充）
        "is_out_page": 0,  // （待补充）
        "name": "system-setting",  // （待补充）
        "node_level": 1,  // （待补充）
        "path": "system-setting",  // （待补充）
        "title": "系统配置",  // （待补充）
      }
      {
        "children": [
          {
            "children": [
            ]  // （待补充）
            "component": "views/data-dictionary/province_city.vue",  // （待补充）
            "fid": 41,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 42,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "province_city",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "province_city",  // （待补充）
            "title": "省份城市",  // （待补充）
          }
        ]  // （待补充）
        "component": "",  // （待补充）
        "fid": 0,  // （待补充）
        "has_sub_node": 1,  // （待补充）
        "icon": "Grid",  // （待补充）
        "id": 41,  // 主键ID
        "is_leaf": false,  // （待补充）
        "is_out_page": 0,  // （待补充）
        "name": "data-dictionary",  // （待补充）
        "node_level": 1,  // （待补充）
        "path": "data-dictionary",  // （待补充）
        "title": "基础数据",  // （待补充）
      }
      {
        "children": [
          {
            "children": [
            ]  // （待补充）
            "component": "views/statistical-report/sales_sampleI_index.vue",  // （待补充）
            "fid": 54,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 55,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 1,  // （待补充）
            "name": "employees",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "employees",  // （待补充）
            "title": "销售小报表",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "component": "views/statistical-report/train_timetable.vue",  // （待补充）
            "fid": 54,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 56,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 1,  // （待补充）
            "name": "train_timetable",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "train_timetable",  // （待补充）
            "title": "列车时刻表",  // （待补充）
          }
        ]  // （待补充）
        "component": "",  // （待补充）
        "fid": 0,  // （待补充）
        "has_sub_node": 1,  // （待补充）
        "icon": "Management",  // （待补充）
        "id": 54,  // 主键ID
        "is_leaf": false,  // （待补充）
        "is_out_page": 0,  // （待补充）
        "name": "report",  // （待补充）
        "node_level": 1,  // （待补充）
        "path": "report",  // （待补充）
        "title": "统计报表",  // （待补充）
      }
      {
        "children": [
          {
            "children": [
            ]  // （待补充）
            "component": "views/business_rela_wf/leave_request_wf_index.vue",  // （待补充）
            "fid": 61,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 62,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "leave_request_wf",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "leave_request_wf",  // （待补充）
            "title": "请假审批",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "component": "views/business_rela_wf/purchase_contract_index.vue",  // （待补充）
            "fid": 61,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 66,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "purchase_contract",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "purchase_contract",  // （待补充）
            "title": "采购合同",  // （待补充）
          }
        ]  // （待补充）
        "component": "",  // （待补充）
        "fid": 0,  // （待补充）
        "has_sub_node": 1,  // （待补充）
        "icon": "Management",  // （待补充）
        "id": 61,  // 主键ID
        "is_leaf": false,  // （待补充）
        "is_out_page": 0,  // （待补充）
        "name": "business_rela_wf",  // （待补充）
        "node_level": 1,  // （待补充）
        "path": "business_rela_wf",  // （待补充）
        "title": "业务审批",  // （待补充）
      }
      {
        "children": [
          {
            "children": [
            ]  // （待补充）
            "component": "views/workflow/workflow_design_index.vue",  // （待补充）
            "fid": 57,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 58,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "wf-design-index",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "wf-design-index",  // （待补充）
            "title": "模板设计",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "component": "views/workflow/workflow_manage_index.vue",  // （待补充）
            "fid": 57,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 60,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "wf_center_manage",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "wf_center_manage",  // （待补充）
            "title": "流程中心",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "component": "views/workflow/index_wait_msg_exclude_users.vue",  // （待补充）
            "fid": 57,  // （待补充）
            "has_sub_node": 0,  // （待补充）
            "icon": "",  // （待补充）
            "id": 65,  // 主键ID
            "is_leaf": false,  // （待补充）
            "is_out_page": 0,  // （待补充）
            "name": "index_wait_msg_exclude_users",  // （待补充）
            "node_level": 2,  // （待补充）
            "path": "index_wait_msg_exclude_users",  // （待补充）
            "title": "首页待办排除人员",  // （待补充）
          }
        ]  // （待补充）
        "component": "",  // （待补充）
        "fid": 0,  // （待补充）
        "has_sub_node": 1,  // （待补充）
        "icon": "Management",  // （待补充）
        "id": 57,  // 主键ID
        "is_leaf": false,  // （待补充）
        "is_out_page": 0,  // （待补充）
        "name": "workflow",  // （待补充）
        "node_level": 1,  // （待补充）
        "path": "workflow",  // （待补充）
        "title": "工作流管理",  // （待补充）
      }
    ]  // （待补充）
    "organization_post_name": "上海xxxx股份有限公司 / 信息化中心",  // （待补充）
    "pass": "",  // （待补充）
    "phone": "158xxxxx929",  // 手机号
    "real_name": "管理员",  // 真实姓名
    "remark": "管理员账号--",  // 备注
    "status": 1,  // 状态
    "updated_at": "2026-09-17 13:35:06",  // 更新时间
    "user_name": "admin",  // 用户账号
    "wf_pre_proxy_user_id": 0,  // （待补充）
    "wf_priority": 5,  // （待补充）
    "wf_proxy_user_id": 0,  // （待补充）
    "wf_proxy_user_name": "",  // （待补充）
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

<a id="get-admin-users-personal_info"></a>
### 接口名称：获取个人信息，每个用户获取属于自己的账号信息
GET  /admin/users/personal_info
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

无参数验证器（直接调用控制器，无表单参数定义）

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "avatar": "/public/storage/uploaded/2021_03/d023d70fff24d7bb237d27cc7c00c11f.png",  // （待补充）
    "created_at": "2021-03-19 00:07:15",  // 创建时间
    "fr_auth_organization_post_id": 35,  // （待补充）
    "id": 1,  // 主键ID
    "last_login_ip": "",  // （待补充）
    "login_times": 62,  // （待补充）
    "organization_post_name": "上海xxxx股份有限公司 / 信息化中心",  // （待补充）
    "pass": "",  // （待补充）
    "phone": "158xxxxx929",  // 手机号
    "real_name": "管理员",  // 真实姓名
    "remark": "管理员账号--",  // 备注
    "status": 1,  // 状态
    "updated_at": "2026-09-17 13:35:06",  // 更新时间
    "user_name": "admin",  // 用户账号
    "wf_pre_proxy_user_id": 0,  // （待补充）
    "wf_priority": 5,  // （待补充）
    "wf_proxy_user_id": 0,  // （待补充）
    "wf_proxy_user_name": "",  // （待补充）
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

<a id="post-admin-users-personal_edit"></a>
### 接口名称：编辑个人信息
POST  /admin/users/personal_edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_name | string | form-data | 是 | 示例内容 |  |
| pass | string | form-data | 是 | 示例内容 |  |
| real_name | string | form-data | 是 | 示例内容 |  |
| avatar | string | form-data | 否 |  |  |
| phone | string | form-data | 否 |  |  |
| status | int | form-data | 是 | 1 |  |
| wf_priority | int | form-data | 是 | 1 |  |
| wf_pre_proxy_user_id | int | form-data | 否 | 0 |  |
| wf_proxy_user_id | int | form-data | 否 | 0 |  |
| fr_auth_organization_post_id | int | form-data | 否 | 0 |  |
| remark | string | form-data | 否 |  |  |
| id | float64 | form-data | 是 | 1 |  |

入参示例（form-data）：

```json
{
  "avatar": "",
  "fr_auth_organization_post_id": 0,
  "id": 1,
  "pass": "示例内容",
  "phone": "",
  "real_name": "示例内容",
  "remark": "",
  "status": 1,
  "user_name": "示例内容",
  "wf_pre_proxy_user_id": 0,
  "wf_priority": 1,
  "wf_proxy_user_id": 0
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

<a id="get-admin-users-has_view_button_list"></a>
### 接口名称：用户获取视图页面拥有的权限按钮
GET  /admin/users/has_view_button_list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| menu_id | float64 | query | 是 | 1 |  |

入参示例（query）：

```json
{
  "menu_id": 1
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": null,  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

