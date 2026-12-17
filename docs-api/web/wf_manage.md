# wf_manage 工作流管理

<a id="get-admin-wf_manage-list"></a>
### 接口名称：查询工作流管理列表
GET  /admin/wf_manage/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| title | string | query | 否 |  |  |
| wf_no | string | query | 否 |  |  |
| tags | string | query | 是 | 示例内容 |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "page": 1,
  "tags": "示例内容",
  "title": "",
  "wf_no": ""
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="get-admin-wf_manage-my_wait_list"></a>
### 接口名称：查询我的待办列表
GET  /admin/wf_manage/my_wait_list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "page": 1
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="get-admin-wf_manage-get_business_one_item"></a>
### 接口名称：根据业务表单编码 + id 查询被审批的不同业务表的单条数据
GET  /admin/wf_manage/get_business_one_item
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| form_id_uuid | string | query | 是 | 示例内容 |  |
| form_page_code | string | query | 是 | 示例内容 |  |

入参示例（query）：

```json
{
  "form_id_uuid": "示例内容",
  "form_page_code": "示例内容"
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

