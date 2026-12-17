# wf_design 工作流模板设计 - 相关的路由

<a id="get-admin-wf_design-get_one"></a>
### 接口名称：查询单条工作流模板设计详情
GET  /admin/wf_design/get_one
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

<a id="get-admin-wf_design-list"></a>
### 接口名称：查询工作流模板设计列表
GET  /admin/wf_design/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| wf_no_or_name | string | query | 否 |  |  |
| wf_version | string | query | 否 |  |  |
| page_name_or_code | string | query | 否 |  |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "page": 1,
  "page_name_or_code": "",
  "wf_no_or_name": "",
  "wf_version": ""
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="post-admin-wf_design-create"></a>
### 接口名称：新增工作流模板设计
POST  /admin/wf_design/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| wf_no | string | form-data | 是 | 示例内容 |  |
| wf_name | string | form-data | 是 | 示例内容 |  |
| wf_version | string | form-data | 是 | 示例内容 |  |
| page_name | string | form-data | 是 | 示例内容 |  |
| page_code | string | form-data | 是 | 示例内容 |  |
| status | int | form-data | 否 | 0 |  |
| remark | string | form-data | 否 |  |  |
| fk_add_user_id | int | form-data | 是 | 1 |  |
| wf_graph | string | form-data | 是 | 示例内容 |  |
| wf_nodeset | string | form-data | 否 |  |  |
| is_update_executing_wf_tpl | int | form-data | 否 | 0 |  |

入参示例（form-data）：

```json
{
  "fk_add_user_id": 1,
  "is_update_executing_wf_tpl": 0,
  "page_code": "示例内容",
  "page_name": "示例内容",
  "remark": "",
  "status": 0,
  "wf_graph": "示例内容",
  "wf_name": "示例内容",
  "wf_no": "示例内容",
  "wf_nodeset": "",
  "wf_version": "示例内容"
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

<a id="post-admin-wf_design-edit"></a>
### 接口名称：更新工作流模板设计
POST  /admin/wf_design/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| wf_no | string | form-data | 是 | 示例内容 |  |
| wf_name | string | form-data | 是 | 示例内容 |  |
| wf_version | string | form-data | 是 | 示例内容 |  |
| page_name | string | form-data | 是 | 示例内容 |  |
| page_code | string | form-data | 是 | 示例内容 |  |
| status | int | form-data | 否 | 0 |  |
| remark | string | form-data | 否 |  |  |
| fk_add_user_id | int | form-data | 是 | 1 |  |
| wf_graph | string | form-data | 是 | 示例内容 |  |
| wf_nodeset | string | form-data | 否 |  |  |
| is_update_executing_wf_tpl | int | form-data | 否 | 0 |  |
| id | float64 | form-data | 是 | 1 |  |

入参示例（form-data）：

```json
{
  "fk_add_user_id": 1,
  "id": 1,
  "is_update_executing_wf_tpl": 0,
  "page_code": "示例内容",
  "page_name": "示例内容",
  "remark": "",
  "status": 0,
  "wf_graph": "示例内容",
  "wf_name": "示例内容",
  "wf_no": "示例内容",
  "wf_nodeset": "",
  "wf_version": "示例内容"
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

<a id="post-admin-wf_design-destroy"></a>
### 接口名称：删除工作流模板设计
POST  /admin/wf_design/destroy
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

