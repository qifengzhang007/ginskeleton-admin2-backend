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

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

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

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="get-admin-users-personal_info"></a>
### 接口名称：获取个人信息，每个用户获取属于自己的账号信息
GET  /admin/users/personal_info
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

无参数验证器（直接调用控制器，无表单参数定义）

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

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

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

