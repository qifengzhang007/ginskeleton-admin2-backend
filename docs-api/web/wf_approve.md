# wf_approve 工作流审批操作

<a id="get-admin-wf_approve-get_cur_step_info"></a>
### 接口名称：查询工作流当前步骤信息
GET  /admin/wf_approve/get_cur_step_info
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| approve_no | string | query | 否 |  |  |
| form_page_code | string | query | 是 | 示例内容 |  |

入参示例（query）：

```json
{
  "approve_no": "",
  "form_page_code": "示例内容"
}
```

出参：

（未获取出参）

出参来源：未采样（HTTP 400，参数校验或业务失败）

<a id="post-admin-wf_approve-handler_action"></a>
### 接口名称：处理工作流操作动作(正常的提交、退回到上一步等)
POST  /admin/wf_approve/handler_action
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - json - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| approve_action | struct | json | 否 | {...} |  |
| approve_action.form_id_uuid | string | json | 是 | 示例内容 |  |
| approve_action.wf_commit_user_id | int | json | 是 | 1 |  |
| approve_action.wf_commit_user_info | string | json | 是 | 示例内容 |  |
| approve_action.wf_no | string | json | 是 | 示例内容 |  |
| approve_action.wf_name | string | json | 是 | 示例内容 |  |
| approve_action.wf_version | string | json | 是 | 示例内容 |  |
| approve_action.page_code | string | json | 是 | 示例内容 |  |
| approve_action.wf_approve_no | string | json | 否 |  |  |
| approve_action.wf_approve_title | string | json | 是 | 示例内容 |  |
| approve_action.wf_node_id | string | json | 是 | 示例内容 |  |
| approve_action.wf_approve_step_current_id | int | json | 否 | 0 |  |
| approve_action.wf_node_type | string | json | 是 | 示例内容 |  |
| approve_action.wf_node_title | string | json | 是 | 示例内容 |  |
| approve_action.is_view | int | json | 否 | 0 |  |
| approve_action.approve_method | int | json | 是 | 1 |  |
| approve_action.wf_action | string | json | 是 | 示例内容 |  |
| approve_action.approve_ideas | string | json | 是 | 示例内容 |  |
| approve_action.addition_user_ids | string | json | 否 |  |  |
| approve_action.mention_user_ids | string | json | 否 |  |  |
| sql_expr | object[] | json | 否 | [{...}] |  |
| sql_expr[].type | string | json | 否 |  |  |
| sql_expr[].action | string | json | 否 |  |  |
| sql_expr[].isActive | bool | json | 否 | true |  |
| sql_expr[].jsCode | string | json | 否 |  |  |
| sql_expr[].sqlCode | string | json | 否 |  |  |
| sql_expr[].sqlCodeReplaced | string | json | 否 |  |  |
| sql_expr[].eleId | string | json | 否 |  |  |
| next_node_approve_params | struct | json | 否 | {...} |  |
| next_node_approve_params.wf_approve_no | string | json | 否 |  |  |
| next_node_approve_params.wf_node_type | string | json | 是 | 示例内容 |  |
| next_node_approve_params.wf_node_id | string | json | 是 | 示例内容 |  |
| next_node_approve_params.wf_node_title | string | json | 是 | 示例内容 |  |
| next_node_approve_params.fk_wf_design_info_id | int | json | 否 | 0 |  |
| next_node_approve_params.approve_method | int | json | 是 | 1 |  |
| next_node_approve_params.approve_set_user_list | object[] | json | 否 | [{...}] |  |
| next_node_approve_params.approve_set_user_list[].id | int | json | 否 | 0 |  |
| next_node_approve_params.approve_set_user_list[].user_name | string | json | 否 |  |  |
| next_node_approve_params.approve_set_user_list[].real_name | string | json | 否 |  |  |
| next_node_approve_params.approve_set_post_list | object[] | json | 否 | [{...}] |  |
| next_node_approve_params.approve_set_post_list[].id | int | json | 否 | 0 |  |
| next_node_approve_params.approve_set_post_list[].title | string | json | 否 |  |  |
| next_node_approve_params.approve_find_user_by_sql_expr | string | json | 否 |  |  |
| next_node_approve_params.approve_find_user_by_sql_expr_replaced | string | json | 否 |  |  |
| next_node_approve_params.exclude_users | object[] | json | 否 | [{...}] |  |
| next_node_approve_params.exclude_users[].id | int | json | 否 | 0 |  |
| next_node_approve_params.exclude_users[].user_name | string | json | 否 |  |  |
| next_node_approve_params.exclude_users[].real_name | string | json | 否 |  |  |
| next_node_approve_params_list | object[] | json | 否 | [{...}] |  |
| next_node_approve_params_list[].wf_approve_no | string | json | 否 |  |  |
| next_node_approve_params_list[].wf_node_type | string | json | 是 | 示例内容 |  |
| next_node_approve_params_list[].wf_node_id | string | json | 是 | 示例内容 |  |
| next_node_approve_params_list[].wf_node_title | string | json | 是 | 示例内容 |  |
| next_node_approve_params_list[].fk_wf_design_info_id | int | json | 否 | 0 |  |
| next_node_approve_params_list[].approve_method | int | json | 是 | 1 |  |
| next_node_approve_params_list[].approve_set_user_list | object[] | json | 否 | [{...}] |  |
| next_node_approve_params_list[].approve_set_user_list[].id | int | json | 否 | 0 |  |
| next_node_approve_params_list[].approve_set_user_list[].user_name | string | json | 否 |  |  |
| next_node_approve_params_list[].approve_set_user_list[].real_name | string | json | 否 |  |  |
| next_node_approve_params_list[].approve_set_post_list | object[] | json | 否 | [{...}] |  |
| next_node_approve_params_list[].approve_set_post_list[].id | int | json | 否 | 0 |  |
| next_node_approve_params_list[].approve_set_post_list[].title | string | json | 否 |  |  |
| next_node_approve_params_list[].approve_find_user_by_sql_expr | string | json | 否 |  |  |
| next_node_approve_params_list[].approve_find_user_by_sql_expr_replaced | string | json | 否 |  |  |
| next_node_approve_params_list[].exclude_users | object[] | json | 否 | [{...}] |  |
| next_node_approve_params_list[].exclude_users[].id | int | json | 否 | 0 |  |
| next_node_approve_params_list[].exclude_users[].user_name | string | json | 否 |  |  |
| next_node_approve_params_list[].exclude_users[].real_name | string | json | 否 |  |  |
| current_wf_graph_data | struct | json | 否 | {...} |  |
| current_wf_graph_data.wf_graph | string | json | 是 | 示例内容 |  |
| current_wf_graph_data.wf_node_set | string | json | 是 | 示例内容 |  |
| node_line_change_params | object[] | json | 否 | [{...}] |  |
| node_line_change_params[].nodeType | string | json | 否 |  |  |
| node_line_change_params[].eleId | string | json | 否 |  |  |
| node_line_change_params[].status | string | json | 否 |  |  |

入参示例（json）：

```json
{
  "approve_action": {
    "addition_user_ids": "",
    "approve_ideas": "示例内容",
    "approve_method": 1,
    "form_id_uuid": "示例内容",
    "is_view": 0,
    "mention_user_ids": "",
    "page_code": "示例内容",
    "wf_action": "示例内容",
    "wf_approve_no": "",
    "wf_approve_step_current_id": 0,
    "wf_approve_title": "示例内容",
    "wf_commit_user_id": 1,
    "wf_commit_user_info": "示例内容",
    "wf_name": "示例内容",
    "wf_no": "示例内容",
    "wf_node_id": "示例内容",
    "wf_node_title": "示例内容",
    "wf_node_type": "示例内容",
    "wf_version": "示例内容"
  },
  "current_wf_graph_data": {
    "wf_graph": "示例内容",
    "wf_node_set": "示例内容"
  },
  "next_node_approve_params": {
    "approve_find_user_by_sql_expr": "",
    "approve_find_user_by_sql_expr_replaced": "",
    "approve_method": 1,
    "approve_set_post_list": [
      {
        "id": 0,
        "title": ""
      }
    ],
    "approve_set_user_list": [
      {
        "id": 0,
        "real_name": "",
        "user_name": ""
      }
    ],
    "exclude_users": [
      {
        "id": 0,
        "real_name": "",
        "user_name": ""
      }
    ],
    "fk_wf_design_info_id": 0,
    "wf_approve_no": "",
    "wf_node_id": "示例内容",
    "wf_node_title": "示例内容",
    "wf_node_type": "示例内容"
  },
  "next_node_approve_params_list": [
    {
      "approve_find_user_by_sql_expr": "",
      "approve_find_user_by_sql_expr_replaced": "",
      "approve_method": 1,
      "approve_set_post_list": [
        {
          "id": 0,
          "title": ""
        }
      ],
      "approve_set_user_list": [
        {
          "id": 0,
          "real_name": "",
          "user_name": ""
        }
      ],
      "exclude_users": [
        {
          "id": 0,
          "real_name": "",
          "user_name": ""
        }
      ],
      "fk_wf_design_info_id": 0,
      "wf_approve_no": "",
      "wf_node_id": "示例内容",
      "wf_node_title": "示例内容",
      "wf_node_type": "示例内容"
    }
  ],
  "node_line_change_params": [
    {
      "eleId": "",
      "nodeType": "",
      "status": ""
    }
  ],
  "sql_expr": [
    {
      "action": "",
      "eleId": "",
      "isActive": true,
      "jsCode": "",
      "sqlCode": "",
      "sqlCodeReplaced": "",
      "type": ""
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

<a id="post-admin-wf_approve-save_current_step"></a>
### 接口名称：保存当前步骤审批信息
POST  /admin/wf_approve/save_current_step
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| wf_action | string | form-data | 是 | 示例内容 |  |
| wf_approve_title | string | form-data | 是 | 示例内容 |  |
| wf_commit_user_info | string | form-data | 是 | 示例内容 |  |
| wf_approve_no | string | form-data | 否 |  |  |
| wf_version | string | form-data | 是 | 示例内容 |  |
| form_id_uuid | string | form-data | 是 | 示例内容 |  |
| wf_node_type | string | form-data | 是 | 示例内容 |  |
| wf_node_id | string | form-data | 是 | 示例内容 |  |
| wf_node_title | string | form-data | 是 | 示例内容 |  |
| approve_method | int | form-data | 是 | 1 |  |
| wf_commit_user_id | int | form-data | 是 | 1 |  |
| mention_user_ids | string | form-data | 否 |  |  |
| wf_approve_ideas | string | form-data | 否 |  |  |
| wf_no | string | form-data | 是 | 示例内容 |  |
| wf_name | string | form-data | 是 | 示例内容 |  |
| page_code | string | form-data | 是 | 示例内容 |  |
| sql_code | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "approve_method": 1,
  "form_id_uuid": "示例内容",
  "mention_user_ids": "",
  "page_code": "示例内容",
  "sql_code": "",
  "wf_action": "示例内容",
  "wf_approve_ideas": "",
  "wf_approve_no": "",
  "wf_approve_title": "示例内容",
  "wf_commit_user_id": 1,
  "wf_commit_user_info": "示例内容",
  "wf_name": "示例内容",
  "wf_no": "示例内容",
  "wf_node_id": "示例内容",
  "wf_node_title": "示例内容",
  "wf_node_type": "示例内容",
  "wf_version": "示例内容"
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

<a id="post-admin-wf_approve-recall_backtostart"></a>
### 接口名称：撤回 + 退回到开始节点
POST  /admin/wf_approve/recall_backtostart
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| back_to | int | form-data | 是 | 1 |  |
| wf_approve_step_current_id | int | form-data | 是 | 1 |  |
| wf_approve_no | string | form-data | 是 | 示例内容 |  |
| node_type | string | form-data | 是 | 示例内容 |  |
| approve_ideas | string | form-data | 是 | 示例内容 |  |
| mention_user_ids | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "approve_ideas": "示例内容",
  "back_to": 1,
  "mention_user_ids": "",
  "node_type": "示例内容",
  "wf_approve_no": "示例内容",
  "wf_approve_step_current_id": 1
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

<a id="post-admin-wf_approve-cur_step_add_approve_user"></a>
### 接口名称：提交时支持 加签（前置）
POST  /admin/wf_approve/cur_step_add_approve_user
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| wf_approve_step_current_id | int | form-data | 是 | 1 |  |
| wf_approve_no | string | form-data | 是 | 示例内容 |  |
| addition_user_ids | string | form-data | 否 |  |  |
| wf_approve_ideas | string | form-data | 否 |  |  |
| sql_code | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "addition_user_ids": "",
  "sql_code": "",
  "wf_approve_ideas": "",
  "wf_approve_no": "示例内容",
  "wf_approve_step_current_id": 1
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

<a id="post-admin-wf_approve-wf_finish_notify"></a>
### 接口名称：工作流完成 - 抄送流程
POST  /admin/wf_approve/wf_finish_notify
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| wf_approve_no | string | form-data | 是 | 示例内容 |  |
| wf_approve_step_current_id | float64 | form-data | 是 | 1 |  |
| wf_node_id | string | form-data | 是 | 示例内容 |  |
| mention_user_ids | string | form-data | 是 | 示例内容 |  |

入参示例（form-data）：

```json
{
  "mention_user_ids": "示例内容",
  "wf_approve_no": "示例内容",
  "wf_approve_step_current_id": 1,
  "wf_node_id": "示例内容"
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

<a id="post-admin-wf_approve-read_mention_msg"></a>
### 接口名称：阅读流程（将知会/抄送消息全部置为已读） - 将该流程编号下属于当前用户的知会消息全部置为已读(只需…
POST  /admin/wf_approve/read_mention_msg
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| wf_approve_no | string | form-data | 是 | 示例内容 |  |

入参示例（form-data）：

```json
{
  "wf_approve_no": "示例内容"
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

<a id="post-admin-wf_approve-wf_abort"></a>
### 接口名称：中止流程
POST  /admin/wf_approve/wf_abort
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| form_id_uuid | string | form-data | 是 | 示例内容 |  |
| wf_approve_cur_step_id | float64 | form-data | 是 | 1 |  |
| page_code | string | form-data | 是 | 示例内容 |  |

入参示例（form-data）：

```json
{
  "form_id_uuid": "示例内容",
  "page_code": "示例内容",
  "wf_approve_cur_step_id": 1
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

<a id="get-admin-wf_approve-intervention_steps"></a>
### 接口名称：流程干预 - 根据流程审批编号查询该流程可以被干预的所有审批节点
GET  /admin/wf_approve/intervention_steps
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| approve_no | string | query | 是 | 示例内容 |  |

入参示例（query）：

```json
{
  "approve_no": "示例内容"
}
```

出参：

（未获取出参）

出参来源：未采样（HTTP 400，参数校验或业务失败）

<a id="get-admin-wf_approve-intervention_step_join_users"></a>
### 接口名称：流程干预 - 根据前端选中步骤的id查询该步骤的审批人信息
GET  /admin/wf_approve/intervention_step_join_users
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| wf_approve_step_current_id | int | query | 是 | 1 |  |

入参示例（query）：

```json
{
  "wf_approve_step_current_id": 1
}
```

出参：

（未获取出参）

出参来源：未采样（HTTP 400，参数校验或业务失败）

<a id="post-admin-wf_approve-intervention_confirm"></a>
### 接口名称：流程干预 - 干预确认(参数使用json方式一次性提交)
POST  /admin/wf_approve/intervention_confirm
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - json - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| target_step_id | int | json | 是 | 1 |  |
| approve_method | int | json | 是 | 1 |  |
| is_delete_history | int | json | 否 | 0 |  |
| join_approve_users_id | object[] | json | 是 | [{...}] |  |
| join_approve_users_id[].user_id | int | json | 是 | 1 |  |
| join_approve_users_id[].status | int | json | 否 | 0 |  |

入参示例（json）：

```json
{
  "approve_method": 1,
  "is_delete_history": 0,
  "join_approve_users_id": [
    {
      "status": 0,
      "user_id": 1
    }
  ],
  "target_step_id": 1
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

<a id="post-admin-wf_approve-wf_destroy"></a>
### 接口名称：删除流程
POST  /admin/wf_approve/wf_destroy
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| wf_approve_no | string | form-data | 是 | 示例内容 |  |
| form_id_uuid | string | form-data | 是 | 示例内容 |  |
| page_code | string | form-data | 是 | 示例内容 |  |

入参示例（form-data）：

```json
{
  "form_id_uuid": "示例内容",
  "page_code": "示例内容",
  "wf_approve_no": "示例内容"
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

