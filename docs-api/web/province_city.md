# province_city 省份城市

<a id="get-admin-province_city-list"></a>
### 接口名称：查询
GET  /admin/province_city/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| name | string | query | 否 |  |  |
| fid | float64 | query | 是 | 1 |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "fid": 1,
  "limit": 1,
  "name": "",
  "page": 1
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="post-admin-province_city-create"></a>
### 接口名称：新增
POST  /admin/province_city/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| fid | float64 | form-data | 是 | 1 |  |
| name | string | form-data | 是 | 示例内容 |  |
| status | float64 | form-data | 是 | 1 |  |
| sort | float64 | form-data | 是 | 1 |  |
| remark | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "fid": 1,
  "name": "示例内容",
  "remark": "",
  "sort": 1,
  "status": 1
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

<a id="post-admin-province_city-edit"></a>
### 接口名称：更新
POST  /admin/province_city/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| name | string | form-data | 是 | 示例内容 |  |
| status | float64 | form-data | 是 | 1 |  |
| sort | float64 | form-data | 是 | 1 |  |
| remark | string | form-data | 否 |  |  |
| id | float64 | form-data | 是 | 1 |  |
| fid | float64 | form-data | 是 | 1 |  |

入参示例（form-data）：

```json
{
  "fid": 1,
  "id": 1,
  "name": "示例内容",
  "remark": "",
  "sort": 1,
  "status": 1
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

<a id="post-admin-province_city-destroy"></a>
### 接口名称：删除
POST  /admin/province_city/destroy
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

<a id="get-admin-province_city-get_sublist"></a>
### 接口名称：根据id查询子级数据
GET  /admin/province_city/get_sublist
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| fid | float64 | query | 是 | 1 |  |

入参示例（query）：

```json
{
  "fid": 1
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

