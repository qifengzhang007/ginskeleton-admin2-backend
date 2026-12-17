# leave_request 请假业务表单

<a id="get-admin-leave_request-list"></a>
### 接口名称：查询
GET  /admin/leave_request/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| title | string | query | 否 |  |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "page": 1,
  "title": ""
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="post-admin-leave_request-create"></a>
### 接口名称：新增
POST  /admin/leave_request/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| action | string | form-data | 是 | 示例内容 |  |
| id | float64 | form-data | 是 | 1 |  |
| title | string | form-data | 是 | 示例内容 |  |
| type | int | form-data | 是 | 1 |  |
| status | int | form-data | 否 | 0 |  |
| start_datetime | string | form-data | 是 | 示例内容 |  |
| end_datetime | string | form-data | 是 | 示例内容 |  |
| request_range | float64 | form-data | 是 | 1 |  |
| reason | string | form-data | 是 | 示例内容 |  |
| remark | string | form-data | 否 |  |  |
| form_page_code | string | form-data | 否 |  |  |
| approve_no | string | form-data | 否 |  |  |
| approve_cur_node | string | form-data | 否 |  |  |
| wf_is_started | int | form-data | 否 | 0 |  |
| wf_commit_user_id | int | form-data | 否 | 0 |  |
| wf_commit_user_info | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "action": "示例内容",
  "approve_cur_node": "",
  "approve_no": "",
  "end_datetime": "示例内容",
  "form_page_code": "",
  "id": 1,
  "reason": "示例内容",
  "remark": "",
  "request_range": 1,
  "start_datetime": "示例内容",
  "status": 0,
  "title": "示例内容",
  "type": 1,
  "wf_commit_user_id": 0,
  "wf_commit_user_info": "",
  "wf_is_started": 0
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

<a id="post-admin-leave_request-edit"></a>
### 接口名称：更新
POST  /admin/leave_request/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| action | string | form-data | 是 | 示例内容 |  |
| id | float64 | form-data | 是 | 1 |  |
| title | string | form-data | 是 | 示例内容 |  |
| type | int | form-data | 是 | 1 |  |
| status | int | form-data | 否 | 0 |  |
| start_datetime | string | form-data | 是 | 示例内容 |  |
| end_datetime | string | form-data | 是 | 示例内容 |  |
| request_range | float64 | form-data | 是 | 1 |  |
| reason | string | form-data | 是 | 示例内容 |  |
| remark | string | form-data | 否 |  |  |
| form_page_code | string | form-data | 否 |  |  |
| approve_no | string | form-data | 否 |  |  |
| approve_cur_node | string | form-data | 否 |  |  |
| wf_is_started | int | form-data | 否 | 0 |  |
| wf_commit_user_id | int | form-data | 否 | 0 |  |
| wf_commit_user_info | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "action": "示例内容",
  "approve_cur_node": "",
  "approve_no": "",
  "end_datetime": "示例内容",
  "form_page_code": "",
  "id": 1,
  "reason": "示例内容",
  "remark": "",
  "request_range": 1,
  "start_datetime": "示例内容",
  "status": 0,
  "title": "示例内容",
  "type": 1,
  "wf_commit_user_id": 0,
  "wf_commit_user_info": "",
  "wf_is_started": 0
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

<a id="post-admin-leave_request-destroy"></a>
### 接口名称：删除
POST  /admin/leave_request/destroy
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| ids | string | form-data | 是 | 示例内容 |  |

入参示例（form-data）：

```json
{
  "ids": "示例内容"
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

