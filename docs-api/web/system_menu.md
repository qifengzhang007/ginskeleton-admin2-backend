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

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": [
    {
      "children": null,  // （待补充）
      "component": "",  // （待补充）
      "fid": 0,  // （待补充）
      "has_sub_node": 1,  // （待补充）
      "icon": "Setting",  // （待补充）
      "id": 2,  // 主键ID
      "is_leaf": false,  // （待补充）
      "is_out_page": 0,  // （待补充）
      "name": "system-setting",  // （待补充）
      "node_level": 0,  // （待补充）
      "path": "/system_setting",  // （待补充）
      "title": "系统配置",  // （待补充）
    }
    {
      "children": null,  // （待补充）
      "component": "",  // （待补充）
      "fid": 0,  // （待补充）
      "has_sub_node": 1,  // （待补充）
      "icon": "Grid",  // （待补充）
      "id": 41,  // 主键ID
      "is_leaf": false,  // （待补充）
      "is_out_page": 0,  // （待补充）
      "name": "data-dictionary",  // （待补充）
      "node_level": 0,  // （待补充）
      "path": "/data_dictionary",  // （待补充）
      "title": "基础数据",  // （待补充）
    }
    {
      "children": null,  // （待补充）
      "component": "views/home/index.vue",  // （待补充）
      "fid": 0,  // （待补充）
      "has_sub_node": 0,  // （待补充）
      "icon": "HomeFilled",  // （待补充）
      "id": 53,  // 主键ID
      "is_leaf": true,  // （待补充）
      "is_out_page": 0,  // （待补充）
      "name": "dynamic_index",  // （待补充）
      "node_level": 0,  // （待补充）
      "path": "",  // （待补充）
      "title": "动态首页",  // （待补充）
    }
    {
      "children": null,  // （待补充）
      "component": "",  // （待补充）
      "fid": 0,  // （待补充）
      "has_sub_node": 1,  // （待补充）
      "icon": "Management",  // （待补充）
      "id": 54,  // 主键ID
      "is_leaf": false,  // （待补充）
      "is_out_page": 0,  // （待补充）
      "name": "report",  // （待补充）
      "node_level": 0,  // （待补充）
      "path": "",  // （待补充）
      "title": "统计报表",  // （待补充）
    }
    {
      "children": null,  // （待补充）
      "component": "",  // （待补充）
      "fid": 0,  // （待补充）
      "has_sub_node": 1,  // （待补充）
      "icon": "Management",  // （待补充）
      "id": 57,  // 主键ID
      "is_leaf": false,  // （待补充）
      "is_out_page": 0,  // （待补充）
      "name": "workflow",  // （待补充）
      "node_level": 0,  // （待补充）
      "path": "",  // （待补充）
      "title": "工作流管理",  // （待补充）
    }
    {
      "children": null,  // （待补充）
      "component": "",  // （待补充）
      "fid": 0,  // （待补充）
      "has_sub_node": 1,  // （待补充）
      "icon": "Management",  // （待补充）
      "id": 61,  // 主键ID
      "is_leaf": false,  // （待补充）
      "is_out_page": 0,  // （待补充）
      "name": "business_rela_wf",  // （待补充）
      "node_level": 0,  // （待补充）
      "path": "",  // （待补充）
      "title": "业务审批",  // （待补充）
    }
  ]  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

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

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "data": [
      {
        "button_list": [
        ]  // （待补充）
        "component": "",  // （待补充）
        "fid": 0,  // （待补充）
        "icon": "Setting",  // （待补充）
        "id": 2,  // 主键ID
        "is_out_page": 0,  // （待补充）
        "loading": false,  // （待补充）
        "name": "system-setting",  // （待补充）
        "node_level": 1,  // （待补充）
        "path": "/system_setting",  // （待补充）
        "remark": "父级菜单的sort值必须 > 子级菜单值",  // 备注
        "sort": 9950,  // （待补充）
        "status": 1,  // 状态
        "title": "系统配置",  // （待补充）
      }
    ]  // 业务数据
    "count": 6,  // 总条数
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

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

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": null,  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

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

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "data": [
      {
        "auto_key": 12,  // （待补充）
        "children": [
        ]  // （待补充）
        "expand": 1,  // （待补充）
        "node_type": "menu",  // （待补充）
        "sort": 0,  // （待补充）
        "system_menu_button_id": 53,  // （待补充）
        "system_menu_fid": 0,  // （待补充）
        "title": "动态首页",  // （待补充）
      }
      {
        // 数组数据仅保留 1 条示例
      }
    ]  // 业务数据
    "counts": 113,  // （待补充）
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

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

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "data": [
      {
        "auth_post_mount_has_menu_id": 343,  // （待补充）
        "auto_key": 1,  // （待补充）
        "children": [
          {
            "auth_post_mount_has_menu_id": 344,  // （待补充）
            "auto_key": 2,  // （待补充）
            "children": [
              {
                "auth_post_mount_has_menu_id": 344,  // （待补充）
                "auto_key": 9,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 885,  // （待补充）
                "system_menu_fid": 39,  // （待补充）
                "title": "子修改",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 344,  // （待补充）
                "auto_key": 10,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 884,  // （待补充）
                "system_menu_fid": 39,  // （待补充）
                "title": "子查询",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 344,  // （待补充）
                "auto_key": 11,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 867,  // （待补充）
                "system_menu_fid": 39,  // （待补充）
                "title": "用户token+动态菜单信息",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 344,  // （待补充）
                "auto_key": 12,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 868,  // （待补充）
                "system_menu_fid": 39,  // （待补充）
                "title": "用户>页面>按钮",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 344,  // （待补充）
                "auto_key": 13,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 872,  // （待补充）
                "system_menu_fid": 39,  // （待补充）
                "title": "组织机构",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 344,  // （待补充）
                "auto_key": 14,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 871,  // （待补充）
                "system_menu_fid": 39,  // （待补充）
                "title": "公共按钮列表",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 344,  // （待补充）
                "auto_key": 15,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 987,  // （待补充）
                "system_menu_fid": 39,  // （待补充）
                "title": "工作流-获取当前步骤信息",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 344,  // （待补充）
                "auto_key": 16,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 988,  // （待补充）
                "system_menu_fid": 39,  // （待补充）
                "title": "工作流-操作动作(提交、退回)",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 344,  // （待补充）
                "auto_key": 17,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 1024,  // （待补充）
                "system_menu_fid": 39,  // （待补充）
                "title": "搜索组织机构",  // （待补充）
              }
            ]  // （待补充）
            "expand": 0,  // （待补充）
            "node_type": "menu",  // （待补充）
            "org_post_id": 1,  // （待补充）
            "system_menu_button_id": 39,  // （待补充）
            "system_menu_fid": 2,  // （待补充）
            "title": "公共权限",  // （待补充）
          }
          {
            "auth_post_mount_has_menu_id": 406,  // （待补充）
            "auto_key": 8,  // （待补充）
            "children": [
              {
                "auth_post_mount_has_menu_id": 406,  // （待补充）
                "auto_key": 23,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 1032,  // （待补充）
                "system_menu_fid": 64,  // （待补充）
                "title": "请假单保存",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 406,  // （待补充）
                "auto_key": 24,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 1033,  // （待补充）
                "system_menu_fid": 64,  // （待补充）
                "title": "工作流-获取当前步骤信息",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 406,  // （待补充）
                "auto_key": 25,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 1034,  // （待补充）
                "system_menu_fid": 64,  // （待补充）
                "title": "工作流-操作动作(提交、退回)",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 406,  // （待补充）
                "auto_key": 26,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 1035,  // （待补充）
                "system_menu_fid": 64,  // （待补充）
                "title": "保存流程",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 406,  // （待补充）
                "auto_key": 27,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 1036,  // （待补充）
                "system_menu_fid": 64,  // （待补充）
                "title": "撤回流程",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 406,  // （待补充）
                "auto_key": 28,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 1037,  // （待补充）
                "system_menu_fid": 64,  // （待补充）
                "title": "流程加签(前置)",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 406,  // （待补充）
                "auto_key": 29,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 1038,  // （待补充）
                "system_menu_fid": 64,  // （待补充）
                "title": "首页待办流程",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 406,  // （待补充）
                "auto_key": 30,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 1039,  // （待补充）
                "system_menu_fid": 64,  // （待补充）
                "title": "抄送/知会已读",  // （待补充）
              }
              {
                "auth_post_mount_has_menu_id": 406,  // （待补充）
                "auto_key": 31,  // （待补充）
                "children": [
                ]  // （待补充）
                "expand": 0,  // （待补充）
                "node_type": "button",  // （待补充）
                "org_post_id": 1,  // （待补充）
                "system_menu_button_id": 1160,  // （待补充）
                "system_menu_fid": 64,  // （待补充）
                "title": "抄送/知会",  // （待补充）
              }
            ]  // （待补充）
            "expand": 0,  // （待补充）
            "node_type": "menu",  // （待补充）
            "org_post_id": 1,  // （待补充）
            "system_menu_button_id": 64,  // （待补充）
            "system_menu_fid": 2,  // （待补充）
            "title": "工作流审批-关联业务保存接口",  // （待补充）
          }
        ]  // （待补充）
        "expand": 1,  // （待补充）
        "node_type": "menu",  // （待补充）
        "org_post_id": 1,  // （待补充）
        "system_menu_button_id": 2,  // （待补充）
        "system_menu_fid": 0,  // （待补充）
        "title": "系统配置",  // （待补充）
      }
      {
        // 数组数据仅保留 1 条示例
      }
    ]  // 业务数据
    "counts": 31,  // （待补充）
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

