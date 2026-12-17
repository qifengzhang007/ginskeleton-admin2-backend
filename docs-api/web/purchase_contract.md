# purchase_contract 采购合同（主表+明细子表） - 需要审批流程

<a id="get-admin-purchase_contract-list"></a>
### 接口名称：查询采购合同列表
GET  /admin/purchase_contract/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| title | string | query | 否 |  |  |
| type | int | query | 是 | 1 |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "page": 1,
  "title": "",
  "type": 1
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="post-admin-purchase_contract-create"></a>
### 接口名称：新增 + 开启操作审计日志
POST  /admin/purchase_contract/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - json - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| action | string | json | 是 | 示例内容 |  |
| id | float64 | json | 是 | 1 |  |
| title | string | json | 是 | 示例内容 |  |
| fk_users_id_draft | int | json | 是 | 1 |  |
| type | int | json | 是 | 1 |  |
| part_a_company | string | json | 是 | 示例内容 |  |
| total_money | float64 | json | 否 | 0 |  |
| summary | string | json | 否 |  |  |
| file_path | string | json | 否 |  |  |
| remark | string | json | 否 |  |  |
| wf_commit_user_id | int | json | 否 | 0 |  |
| wf_commit_user_info | string | json | 否 |  |  |
| children | object[] | json | 否 | [{...}] |  |
| children[].id | int64 | json | 否 | 0 |  |
| children[].fk_purchase_contract_id | int | json | 否 | 0 |  |
| children[].name | string | json | 是 | 示例内容 |  |
| children[].spec | string | json | 否 |  |  |
| children[].num | int | json | 是 | 1 |  |
| children[].price | float64 | json | 否 | 0 |  |
| children[].total | float64 | json | 否 | 0 |  |
| children[].remark | string | json | 否 |  |  |
| children[].created_at | string | json | 否 |  |  |
| children[].updated_at | string | json | 否 |  |  |
| children_deleted_ids | string | json | 否 |  |  |

入参示例（json）：

```json
{
  "action": "示例内容",
  "children": [
    {
      "created_at": "",
      "fk_purchase_contract_id": 0,
      "id": 0,
      "name": "示例内容",
      "num": 1,
      "price": 0,
      "remark": "",
      "spec": "",
      "total": 0,
      "updated_at": ""
    }
  ],
  "children_deleted_ids": "",
  "file_path": "",
  "fk_users_id_draft": 1,
  "id": 1,
  "part_a_company": "示例内容",
  "remark": "",
  "summary": "",
  "title": "示例内容",
  "total_money": 0,
  "type": 1,
  "wf_commit_user_id": 0,
  "wf_commit_user_info": ""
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

<a id="post-admin-purchase_contract-edit"></a>
### 接口名称：更新 + 开启操作审计日志
POST  /admin/purchase_contract/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - json - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| action | string | json | 是 | 示例内容 |  |
| id | float64 | json | 是 | 1 |  |
| title | string | json | 是 | 示例内容 |  |
| fk_users_id_draft | int | json | 是 | 1 |  |
| type | int | json | 是 | 1 |  |
| part_a_company | string | json | 是 | 示例内容 |  |
| total_money | float64 | json | 否 | 0 |  |
| summary | string | json | 否 |  |  |
| file_path | string | json | 否 |  |  |
| remark | string | json | 否 |  |  |
| wf_commit_user_id | int | json | 否 | 0 |  |
| wf_commit_user_info | string | json | 否 |  |  |
| children | object[] | json | 否 | [{...}] |  |
| children[].id | int64 | json | 否 | 0 |  |
| children[].fk_purchase_contract_id | int | json | 否 | 0 |  |
| children[].name | string | json | 是 | 示例内容 |  |
| children[].spec | string | json | 否 |  |  |
| children[].num | int | json | 是 | 1 |  |
| children[].price | float64 | json | 否 | 0 |  |
| children[].total | float64 | json | 否 | 0 |  |
| children[].remark | string | json | 否 |  |  |
| children[].created_at | string | json | 否 |  |  |
| children[].updated_at | string | json | 否 |  |  |
| children_deleted_ids | string | json | 否 |  |  |

入参示例（json）：

```json
{
  "action": "示例内容",
  "children": [
    {
      "created_at": "",
      "fk_purchase_contract_id": 0,
      "id": 0,
      "name": "示例内容",
      "num": 1,
      "price": 0,
      "remark": "",
      "spec": "",
      "total": 0,
      "updated_at": ""
    }
  ],
  "children_deleted_ids": "",
  "file_path": "",
  "fk_users_id_draft": 1,
  "id": 1,
  "part_a_company": "示例内容",
  "remark": "",
  "summary": "",
  "title": "示例内容",
  "total_money": 0,
  "type": 1,
  "wf_commit_user_id": 0,
  "wf_commit_user_info": ""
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

<a id="post-admin-purchase_contract-destroy"></a>
### 接口名称：批量删除 + 开启操作审计日志
POST  /admin/purchase_contract/destroy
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

<a id="get-admin-purchase_contract-children_list"></a>
### 接口名称：根据主表id查询明细子表数据
GET  /admin/purchase_contract/children_list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| fk_purchase_contract_id | int | query | 是 | 1 |  |

入参示例（query）：

```json
{
  "fk_purchase_contract_id": 1
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

