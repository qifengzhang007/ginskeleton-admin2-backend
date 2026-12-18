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

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "data": [
      {
        "created_at": "2021-03-20 17:34:36",  // 创建时间
        "fid": 1,  // （待补充）
        "id": 2,  // 主键ID
        "name": "北京",  // （待补充）
        "node_level": 1,  // （待补充）
        "remark": "",  // 备注
        "sort": 0,  // （待补充）
        "status": 1,  // 状态
        "updated_at": "2022-05-28 14:07:44",  // 更新时间
      }
    ]  // 业务数据
    "count": 34,  // 总条数
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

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

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": [
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 2,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "北京",  // （待补充）
      "updated_at": "2022-05-28 14:07:44",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 3,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "安徽",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 4,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "福建",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 5,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "甘肃",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 6,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "广东",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 7,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "广西",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 8,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "贵州",  // （待补充）
      "updated_at": "2022-05-28 14:09:25",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 9,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "海南",  // （待补充）
      "updated_at": "2022-05-28 14:09:49",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 10,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "河北",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 11,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "河南",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 12,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "黑龙江",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 13,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "湖北",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 14,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "湖南",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 15,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "吉林",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 16,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "江苏",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 17,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "江西",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 18,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "辽宁",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 19,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "内蒙古",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 20,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "宁夏",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 21,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "青海",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 22,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "山东",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 23,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "山西",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 24,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "陕西",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 25,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "上海",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 26,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "四川",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 27,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "天津",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 28,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "西藏",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 29,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "新疆",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 30,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "云南",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 31,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "浙江",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 32,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "重庆",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 33,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "香港",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 34,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "澳门",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
    {
      "children": null,  // （待补充）
      "created_at": "2021-03-20 17:34:36",  // 创建时间
      "fid": 1,  // （待补充）
      "id": 35,  // 主键ID
      "is_leaf": false,  // （待补充）
      "loading": false,  // （待补充）
      "node_level": 1,  // （待补充）
      "remark": "",  // 备注
      "selected": 0,  // （待补充）
      "sort": 0,  // （待补充）
      "status": 1,  // 状态
      "title": "台湾",  // （待补充）
      "updated_at": "2021-03-20 17:34:36",  // 更新时间
    }
  ]  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

