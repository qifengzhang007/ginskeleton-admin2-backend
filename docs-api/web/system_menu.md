# system_menu 系统菜单

<a id="get-admin-system_menu-get_by_fid"></a>
### 接口名称：根据fid查询系统菜单列表
GET  /admin/system_menu/get_by_fid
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

<a id="get-admin-system_menu-list"></a>
### 接口名称：查询系统菜单列表
GET  /admin/system_menu/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| title | string | query | 否 |  |  |
| fid | float64 | query | 否 | 0 |  |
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

<a id="post-admin-system_menu-create"></a>
### 接口名称：新增系统菜单
POST  /admin/system_menu/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - json - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| title | string | json | 是 | 示例内容 |  |
| icon | string | json | 否 |  |  |
| fid | float64 | json | 是 | 1 |  |
| status | float64 | json | 是 | 1 |  |
| is_out_page | float64 | json | 是 | 1 |  |
| sort | float64 | json | 是 | 1 |  |
| name | string | json | 是 | 示例内容 |  |
| path | string | json | 否 |  |  |
| component | string | json | 否 |  |  |
| remark | string | json | 否 |  |  |
| button_delete | string | json | 否 |  |  |
| button_array | object[] | json | 否 | [{...}] |  |
| button_array[].id | int64 | json | 否 | 0 |  |
| button_array[].fr_auth_system_menu_id | int64 | json | 否 | 0 |  |
| button_array[].fr_auth_button_cn_en_id | int64 | json | 否 | 0 |  |
| button_array[].button_alias_name | string | json | 否 |  |  |
| button_array[].request_url | string | json | 否 |  |  |
| button_array[].request_method | string | json | 否 |  |  |
| button_array[].remark | string | json | 否 |  |  |
| button_array[].status | int64 | json | 否 | 0 |  |

入参示例（json）：

```json
{
  "button_array": [
    {
      "button_alias_name": "",
      "fr_auth_button_cn_en_id": 0,
      "fr_auth_system_menu_id": 0,
      "id": 0,
      "remark": "",
      "request_method": "",
      "request_url": "",
      "status": 0
    }
  ],
  "button_delete": "",
  "component": "",
  "fid": 1,
  "icon": "",
  "is_out_page": 1,
  "name": "示例内容",
  "path": "",
  "remark": "",
  "sort": 1,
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

<a id="post-admin-system_menu-edit"></a>
### 接口名称：更新系统菜单
POST  /admin/system_menu/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - json - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| id | int64 | json | 否 | 0 |  |
| title | string | json | 是 | 示例内容 |  |
| icon | string | json | 否 |  |  |
| fid | float64 | json | 是 | 1 |  |
| status | float64 | json | 是 | 1 |  |
| is_out_page | float64 | json | 是 | 1 |  |
| sort | float64 | json | 是 | 1 |  |
| name | string | json | 是 | 示例内容 |  |
| path | string | json | 否 |  |  |
| component | string | json | 否 |  |  |
| remark | string | json | 否 |  |  |
| button_delete | string | json | 否 |  |  |
| button_array | object[] | json | 否 | [{...}] |  |
| button_array[].id | int64 | json | 否 | 0 |  |
| button_array[].fr_auth_system_menu_id | int64 | json | 否 | 0 |  |
| button_array[].fr_auth_button_cn_en_id | int64 | json | 否 | 0 |  |
| button_array[].button_alias_name | string | json | 否 |  |  |
| button_array[].request_url | string | json | 否 |  |  |
| button_array[].request_method | string | json | 否 |  |  |
| button_array[].remark | string | json | 否 |  |  |
| button_array[].status | int64 | json | 否 | 0 |  |

入参示例（json）：

```json
{
  "button_array": [
    {
      "button_alias_name": "",
      "fr_auth_button_cn_en_id": 0,
      "fr_auth_system_menu_id": 0,
      "id": 0,
      "remark": "",
      "request_method": "",
      "request_url": "",
      "status": 0
    }
  ],
  "button_delete": "",
  "component": "",
  "fid": 1,
  "icon": "",
  "id": 0,
  "is_out_page": 1,
  "name": "示例内容",
  "path": "",
  "remark": "",
  "sort": 1,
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

<a id="post-admin-system_menu-destroy"></a>
### 接口名称：删除系统菜单
POST  /admin/system_menu/destroy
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

<a id="get-admin-system_menu-mount_auth_button"></a>
### 接口名称：系统菜单拥有的待分配所有权限按钮
GET  /admin/system_menu/mount_auth_button
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| fr_auth_system_menu_id | float64 | query | 是 | 1 |  |

入参示例（query）：

```json
{
  "fr_auth_system_menu_id": 1
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="post-admin-system_menu-assgin_to_org"></a>
### 接口名称：为部门、岗位分配菜单、按钮权限
POST  /admin/system_menu/assgin_to_org
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - json - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| menu_list | object[] | json | 否 | [{...}] |  |
| menu_list[].node_type | string | json | 是 | 示例内容 |  |
| menu_list[].org_post_id | int64 | json | 是 | 1 |  |
| menu_list[].system_menu_button_id | int64 | json | 是 | 1 |  |
| menu_list[].title | string | json | 否 |  |  |
| menu_list[].system_menu_fid | int64 | json | 是 | 1 |  |
| button_list | object[] | json | 否 | [{...}] |  |
| button_list[].node_type | string | json | 是 | 示例内容 |  |
| button_list[].org_post_id | int64 | json | 是 | 1 |  |
| button_list[].system_menu_button_id | int64 | json | 是 | 1 |  |
| button_list[].title | string | json | 否 |  |  |
| button_list[].system_menu_fid | int64 | json | 是 | 1 |  |

入参示例（json）：

```json
{
  "button_list": [
    {
      "node_type": "示例内容",
      "org_post_id": 1,
      "system_menu_button_id": 1,
      "system_menu_fid": 1,
      "title": ""
    }
  ],
  "menu_list": [
    {
      "node_type": "示例内容",
      "org_post_id": 1,
      "system_menu_button_id": 1,
      "system_menu_fid": 1,
      "title": ""
    }
  ]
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

<a id="post-admin-system_menu-del_auth_from_org"></a>
### 接口名称：删除已分配给部门岗位的系统菜单、按钮
POST  /admin/system_menu/del_auth_from_org
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| post_mount_has_menu_id | float64 | form-data | 否 | 0 |  |
| post_mount_has_menu_button_id | float64 | form-data | 否 | 0 |  |
| node_type | string | form-data | 否 | 示例内容 |  |

入参示例（form-data）：

```json
{
  "node_type": "示例内容",
  "post_mount_has_menu_button_id": 0,
  "post_mount_has_menu_id": 0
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

<a id="get-admin-system_menu-all_list"></a>
### 接口名称：待分配系统菜单、按钮属性列表
GET  /admin/system_menu/all_list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| title | string | query | 否 |  |  |

入参示例（query）：

```json
{
  "title": ""
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="get-admin-system_menu-assgined_list"></a>
### 接口名称：已分配给部门、岗位的菜单、按钮
GET  /admin/system_menu/assgined_list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| org_post_id | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "org_post_id": 1
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

