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

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": [
    {
      "children": null,  // （待补充）
      "fid": 0,  // （待补充）
      "id": 1,  // 主键ID
      "is_leaf": false,  // （待补充）
      "path_info": "0,1",  // （待补充）
      "remark": "",  // 备注
      "status": "1",  // 状态
      "title": "上海xxxx股份有限公司",  // （待补充）
    }
  ]  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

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

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "data": [
      {
        "children": [
          {
            "children": [
              {
                "children": [
                ]  // （待补充）
                "fid": 2,  // （待补充）
                "id": 11,  // 主键ID
                "is_leaf": true,  // （待补充）
                "path_info": "0,1,2,11",  // （待补充）
                "remark": "",  // 备注
                "status": "1",  // 状态
                "title": "总经理",  // （待补充）
              }
              {
                "children": [
                ]  // （待补充）
                "fid": 2,  // （待补充）
                "id": 12,  // 主键ID
                "is_leaf": true,  // （待补充）
                "path_info": "0,1,2,12",  // （待补充）
                "remark": "",  // 备注
                "status": "1",  // 状态
                "title": "副总经理",  // （待补充）
              }
            ]  // （待补充）
            "fid": 1,  // （待补充）
            "id": 2,  // 主键ID
            "is_leaf": false,  // （待补充）
            "path_info": "0,1,2",  // （待补充）
            "remark": "",  // 备注
            "status": "1",  // 状态
            "title": "经营班子",  // （待补充）
          }
          {
            "children": [
              {
                "children": [
                ]  // （待补充）
                "fid": 3,  // （待补充）
                "id": 13,  // 主键ID
                "is_leaf": true,  // （待补充）
                "path_info": "0,1,3,13",  // （待补充）
                "remark": "",  // 备注
                "status": "1",  // 状态
                "title": "财务部部长",  // （待补充）
              }
              {
                "children": [
                ]  // （待补充）
                "fid": 3,  // （待补充）
                "id": 14,  // 主键ID
                "is_leaf": true,  // （待补充）
                "path_info": "0,1,3,14",  // （待补充）
                "remark": "",  // 备注
                "status": "1",  // 状态
                "title": "科员",  // （待补充）
              }
            ]  // （待补充）
            "fid": 1,  // （待补充）
            "id": 3,  // 主键ID
            "is_leaf": false,  // （待补充）
            "path_info": "0,1,3",  // （待补充）
            "remark": "",  // 备注
            "status": "1",  // 状态
            "title": "财务部",  // （待补充）
          }
          {
            "children": [
              {
                "children": [
                ]  // （待补充）
                "fid": 4,  // （待补充）
                "id": 15,  // 主键ID
                "is_leaf": true,  // （待补充）
                "path_info": "0,1,4,15",  // （待补充）
                "remark": "",  // 备注
                "status": "1",  // 状态
                "title": "采购部部长",  // （待补充）
              }
              {
                "children": [
                ]  // （待补充）
                "fid": 4,  // （待补充）
                "id": 16,  // 主键ID
                "is_leaf": true,  // （待补充）
                "path_info": "0,1,4,16",  // （待补充）
                "remark": "",  // 备注
                "status": "1",  // 状态
                "title": "采购员",  // （待补充）
              }
            ]  // （待补充）
            "fid": 1,  // （待补充）
            "id": 4,  // 主键ID
            "is_leaf": false,  // （待补充）
            "path_info": "0,1,4",  // （待补充）
            "remark": "",  // 备注
            "status": "1",  // 状态
            "title": "采购部",  // （待补充）
          }
          {
            "children": [
              {
                "children": [
                ]  // （待补充）
                "fid": 5,  // （待补充）
                "id": 38,  // 主键ID
                "is_leaf": true,  // （待补充）
                "path_info": "0,1,5,38",  // （待补充）
                "remark": "",  // 备注
                "status": "1",  // 状态
                "title": "营销主管",  // （待补充）
              }
            ]  // （待补充）
            "fid": 1,  // （待补充）
            "id": 5,  // 主键ID
            "is_leaf": false,  // （待补充）
            "path_info": "0,1,5",  // （待补充）
            "remark": "",  // 备注
            "status": "1",  // 状态
            "title": "市场部",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "fid": 1,  // （待补充）
            "id": 6,  // 主键ID
            "is_leaf": true,  // （待补充）
            "path_info": "0,1,6",  // （待补充）
            "remark": "",  // 备注
            "status": "1",  // 状态
            "title": "质量部",  // （待补充）
          }
          {
            "children": [
            ]  // （待补充）
            "fid": 1,  // （待补充）
            "id": 7,  // 主键ID
            "is_leaf": true,  // （待补充）
            "path_info": "0,1,7",  // （待补充）
            "remark": "",  // 备注
            "status": "1",  // 状态
            "title": "综合部",  // （待补充）
          }
          {
            "children": [
              {
                "children": [
                ]  // （待补充）
                "fid": 8,  // （待补充）
                "id": 9,  // 主键ID
                "is_leaf": true,  // （待补充）
                "path_info": "0,1,8,9",  // （待补充）
                "remark": "",  // 备注
                "status": "1",  // 状态
                "title": "技术总监",  // （待补充）
              }
              {
                "children": [
                ]  // （待补充）
                "fid": 8,  // （待补充）
                "id": 10,  // 主键ID
                "is_leaf": true,  // （待补充）
                "path_info": "0,1,8,10",  // （待补充）
                "remark": "",  // 备注
                "status": "1",  // 状态
                "title": "研发总监",  // （待补充）
              }
              {
                "children": [
                ]  // （待补充）
                "fid": 8,  // （待补充）
                "id": 32,  // 主键ID
                "is_leaf": true,  // （待补充）
                "path_info": "0,1,8,32",  // （待补充）
                "remark": "",  // 备注
                "status": "1",  // 状态
                "title": "软件开发",  // （待补充）
              }
            ]  // （待补充）
            "fid": 1,  // （待补充）
            "id": 8,  // 主键ID
            "is_leaf": false,  // （待补充）
            "path_info": "0,1,8",  // （待补充）
            "remark": "",  // 备注
            "status": "1",  // 状态
            "title": "研发部",  // （待补充）
          }
          {
            "children": [
              {
                "children": [
                ]  // （待补充）
                "fid": 35,  // （待补充）
                "id": 36,  // 主键ID
                "is_leaf": true,  // （待补充）
                "path_info": "0,1,35,36",  // （待补充）
                "remark": "admin 可以设置在此岗位",  // 备注
                "status": "1",  // 状态
                "title": "超级管理员",  // （待补充）
              }
              {
                "children": [
                ]  // （待补充）
                "fid": 35,  // （待补充）
                "id": 46,  // 主键ID
                "is_leaf": true,  // （待补充）
                "path_info": "0,1,35,46",  // （待补充）
                "remark": "",  // 备注
                "status": "1",  // 状态
                "title": "测试节点261030",  // （待补充）
              }
            ]  // （待补充）
            "fid": 1,  // （待补充）
            "id": 35,  // 主键ID
            "is_leaf": false,  // （待补充）
            "path_info": "0,1,35",  // （待补充）
            "remark": "主要将系统运维的人员设置在此部门，负责本系统的所有操作",  // 备注
            "status": "1",  // 状态
            "title": "信息化中心",  // （待补充）
          }
        ]  // （待补充）
        "fid": 0,  // （待补充）
        "id": 1,  // 主键ID
        "is_leaf": false,  // （待补充）
        "path_info": "0,1",  // （待补充）
        "remark": "",  // 备注
        "status": "1",  // 状态
        "title": "上海xxxx股份有限公司",  // （待补充）
      }
    ]  // 业务数据
    "org_ids": "[7,16,32,0,1,5,12,14,36,9,10,15,3,4,8,11,13,35,38,46,2,6]",  // （待补充）
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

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

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "data": [
      {
        "created_at": "2026-07-19 17:40:39",  // 创建时间
        "fid": 0,  // （待补充）
        "id": 1,  // 主键ID
        "path_info": "0,1",  // （待补充）
        "remark": "",  // 备注
        "status": 1,  // 状态
        "title": "上海xxxx股份有限公司",  // （待补充）
        "updated_at": "2020-12-01 14:03:59",  // 更新时间
      }
    ]  // 业务数据
    "count": 1,  // 总条数
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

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

