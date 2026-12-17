# organization 组织机构、岗位

<a id="get-admin-organization-get_by_fid"></a>
### 接口名称：根据fid查询组织机构、岗位列表
GET  /admin/organization/get_by_fid
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| fid | float64 | query | 否 | 0 |  |

入参示例（query）：

```json
{
  "fid": 0
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="get-admin-organization-get_org_list_by_names"></a>
### 接口名称：根据组织机构名称查询组织机构列表
GET  /admin/organization/get_org_list_by_names
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| org_name | string | query | 否 |  |  |

入参示例（query）：

```json
{
  "org_name": ""
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="get-admin-organization-list"></a>
### 接口名称：查询组织机构、岗位列表
GET  /admin/organization/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| fid | float64 | query | 否 | 0 |  |
| title | string | query | 否 |  |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "fid": 0,
  "limit": 1,
  "page": 1,
  "title": ""
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="post-admin-organization-create"></a>
### 接口名称：新增组织机构、岗位
POST  /admin/organization/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| fid | float64 | form-data | 是 | 1 |  |
| title | string | form-data | 是 | 示例内容 |  |
| status | float64 | form-data | 是 | 1 |  |
| remark | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "fid": 1,
  "remark": "",
  "status": 1,
  "title": "示例内容"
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

<a id="post-admin-organization-edit"></a>
### 接口名称：更新组织机构、岗位
POST  /admin/organization/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| id | float64 | form-data | 是 | 1 |  |
| fid | float64 | form-data | 是 | 1 |  |
| title | string | form-data | 是 | 示例内容 |  |
| status | float64 | form-data | 是 | 1 |  |
| remark | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "fid": 1,
  "id": 1,
  "remark": "",
  "status": 1,
  "title": "示例内容"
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

<a id="post-admin-organization-destroy"></a>
### 接口名称：删除组织机构、岗位
POST  /admin/organization/destroy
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

