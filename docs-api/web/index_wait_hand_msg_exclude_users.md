# index_wait_hand_msg_exclude_users 流程待办消息-首页展示时需要排除的人员

<a id="get-admin-index_wait_hand_msg_exclude_users-list"></a>
### 接口名称：查询
GET  /admin/index_wait_hand_msg_exclude_users/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_name | string | query | 否 |  |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "page": 1,
  "user_name": ""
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
        "created_at": "2026-10-29 22:29:12",  // 创建时间
        "fk_users_id_exclude": 3,  // （待补充）
        "id": 1,  // 主键ID
        "real_name": "博士001",  // 真实姓名
        "remark": "",  // 备注
        "updated_at": "2026-10-29 22:52:30",  // 更新时间
        "user_name": "boshi",  // 用户账号
      }
    ]  // 业务数据
    "count": 1,  // 总条数
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:48）

<a id="post-admin-index_wait_hand_msg_exclude_users-create"></a>
### 接口名称：新增 + 开启操作审计日志
POST  /admin/index_wait_hand_msg_exclude_users/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| fk_users_id_exclude | float64 | form-data | 是 | 1 |  |
| remark | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "fk_users_id_exclude": 1,
  "remark": ""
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

<a id="post-admin-index_wait_hand_msg_exclude_users-edit"></a>
### 接口名称：更新 + 开启操作审计日志
POST  /admin/index_wait_hand_msg_exclude_users/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| fk_users_id_exclude | float64 | form-data | 是 | 1 |  |
| remark | string | form-data | 否 |  |  |
| id | float64 | form-data | 是 | 1 |  |

入参示例（form-data）：

```json
{
  "fk_users_id_exclude": 1,
  "id": 1,
  "remark": ""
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

<a id="post-admin-index_wait_hand_msg_exclude_users-destroy"></a>
### 接口名称：删除 + 开启操作审计日志
POST  /admin/index_wait_hand_msg_exclude_users/destroy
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

