# button 按钮模块

<a id="get-admin-button-list"></a>
### 接口名称：查询
GET  /admin/button/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| button_name | string | query | 否 |  |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "button_name": "",
  "limit": 1,
  "page": 1
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="post-admin-button-create"></a>
### 接口名称：新增
POST  /admin/button/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| en_name | string | form-data | 是 | 示例内容 |  |
| cn_name | string | form-data | 是 | 示例内容 |  |
| color | string | form-data | 是 | 示例内容 |  |
| allow_method | string | form-data | 是 | 示例内容 |  |
| status | float64 | form-data | 是 | 1 |  |
| remark | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "allow_method": "示例内容",
  "cn_name": "示例内容",
  "color": "示例内容",
  "en_name": "示例内容",
  "remark": "",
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

<a id="post-admin-button-edit"></a>
### 接口名称：更新
POST  /admin/button/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| en_name | string | form-data | 是 | 示例内容 |  |
| cn_name | string | form-data | 是 | 示例内容 |  |
| color | string | form-data | 是 | 示例内容 |  |
| allow_method | string | form-data | 是 | 示例内容 |  |
| status | float64 | form-data | 是 | 1 |  |
| remark | string | form-data | 否 |  |  |
| id | float64 | form-data | 是 | 1 |  |

入参示例（form-data）：

```json
{
  "allow_method": "示例内容",
  "cn_name": "示例内容",
  "color": "示例内容",
  "en_name": "示例内容",
  "id": 1,
  "remark": "",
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

<a id="post-admin-button-destroy"></a>
### 接口名称：删除
POST  /admin/button/destroy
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

