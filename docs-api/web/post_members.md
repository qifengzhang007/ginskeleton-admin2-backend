# post_members 岗位成员

<a id="get-admin-post_members-list"></a>
### 接口名称：查询岗位成员列表
GET  /admin/post_members/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| org_post_id | float64 | query | 是 | 1 |  |
| user_name | string | query | 否 |  |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "org_post_id": 1,
  "page": 1,
  "user_name": ""
}
```

出参：

（未获取出参）

出参来源：未采样（HTTP 400，参数校验或业务失败）

<a id="post-admin-post_members-create"></a>
### 接口名称：新增岗位成员
POST  /admin/post_members/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - json - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| org_post_id | float64 | json | 是 | 1 |  |
| user_id | float64 | json | 是 | 1 |  |
| status | float64 | json | 是 | 1 |  |
| remark | string | json | 否 |  |  |
| is_system_manage | int | json | 否 | 0 |  |
| del_extra_org_ids | string | json | 否 |  |  |
| children | object[] | json | 否 | [{...}] |  |
| children[].id | int | json | 否 | 0 |  |
| children[].fk_auth_organization_post_id | int | json | 否 | 0 |  |
| children[].has_auth_organization_post_id | int | json | 否 | 0 |  |
| children[].status | int | json | 否 | 0 |  |
| children[].remark | string | json | 否 |  |  |

入参示例（json）：

```json
{
  "children": [
    {
      "fk_auth_organization_post_id": 0,
      "has_auth_organization_post_id": 0,
      "id": 0,
      "remark": "",
      "status": 0
    }
  ],
  "del_extra_org_ids": "",
  "is_system_manage": 0,
  "org_post_id": 1,
  "remark": "",
  "status": 1,
  "user_id": 1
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

<a id="post-admin-post_members-edit"></a>
### 接口名称：更新岗位成员
POST  /admin/post_members/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - json - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| id | int | json | 否 | 0 |  |
| org_post_id | float64 | json | 是 | 1 |  |
| user_id | float64 | json | 是 | 1 |  |
| status | float64 | json | 是 | 1 |  |
| remark | string | json | 否 |  |  |
| is_system_manage | int | json | 否 | 0 |  |
| del_extra_org_ids | string | json | 否 |  |  |
| children | object[] | json | 否 | [{...}] |  |
| children[].id | int | json | 否 | 0 |  |
| children[].fk_auth_organization_post_id | int | json | 否 | 0 |  |
| children[].has_auth_organization_post_id | int | json | 否 | 0 |  |
| children[].status | int | json | 否 | 0 |  |
| children[].remark | string | json | 否 |  |  |

入参示例（json）：

```json
{
  "children": [
    {
      "fk_auth_organization_post_id": 0,
      "has_auth_organization_post_id": 0,
      "id": 0,
      "remark": "",
      "status": 0
    }
  ],
  "del_extra_org_ids": "",
  "id": 0,
  "is_system_manage": 0,
  "org_post_id": 1,
  "remark": "",
  "status": 1,
  "user_id": 1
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

<a id="post-admin-post_members-destroy"></a>
### 接口名称：删除岗位成员
POST  /admin/post_members/destroy
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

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

<a id="get-admin-post_members-extra_org_list"></a>
### 接口名称：查询岗位扩展的数据权限节点
GET  /admin/post_members/extra_org_list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| fk_auth_organization_post_id | int | query | 是 | 1 |  |

入参示例（query）：

```json
{
  "fk_auth_organization_post_id": 1
}
```

出参：

（未获取出参）

出参来源：未采样（HTTP 400，参数校验或业务失败）

