# auth_analysis 权限分析

<a id="get-admin-auth_analysis-user_list_with_post"></a>
### 接口名称：查询用户拥有的岗位列表
GET  /admin/auth_analysis/user_list_with_post
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| real_name | string | query | 否 |  |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "page": 1,
  "real_name": ""
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="get-admin-auth_analysis-has_auth_list"></a>
### 接口名称：查询用户已分配的权限列表
GET  /admin/auth_analysis/has_auth_list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| id | float64 | query | 是 | 1 |  |

入参示例（query）：

```json
{
  "id": 1
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="get-admin-auth_analysis-user_with_vertical_post_name"></a>
### 接口名称：查询用户垂直岗位名称
GET  /admin/auth_analysis/user_with_vertical_post_name
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_id | int | query | 是 | 1 |  |

入参示例（query）：

```json
{
  "user_id": 1
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="post-admin-auth_analysis-moc_other_user"></a>
### 接口名称：模拟其他用户登录
POST  /admin/auth_analysis/moc_other_user
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| target_user_id | int | form-data | 否 | 1 |  |

入参示例（form-data）：

```json
{
  "target_user_id": 1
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

