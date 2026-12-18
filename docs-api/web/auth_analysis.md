# auth_analysis 权限分析

<a id="get-admin-auth_analysis-user_list_with_post"></a>
### 接口名称：查询用户拥有的岗位列表
GET  /admin/auth_analysis/user_list_with_post
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| real_name | string | query | 否 |  |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "page": 1,
  "real_name": ""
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
        "id": 1,  // 主键ID
        "post_name": "软件开发 | 超级管理员",  // （待补充）
        "real_name": "管理员",  // 真实姓名
        "user_name": "admin",  // 用户账号
      }
    ]  // 业务数据
    "count": 4,  // 总条数
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

<a id="get-admin-auth_analysis-has_auth_list"></a>
### 接口名称：查询用户已分配的权限列表
GET  /admin/auth_analysis/has_auth_list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| id | float64 | query | 是 | 1 |  |

入参示例（query）：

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
  "data": [
    {
      "children": [
        {
          "children": [
            {
              "children": [
                {
                  "children": [
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000809,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 32500,  // （待补充）
                          "title": "新增",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000808,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 32500,  // （待补充）
                          "title": "修改",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000807,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 32500,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 32500,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 32400,  // （待补充）
                      "title": "用户管理",  // （待补充）
                    }
                  ]  // （待补充）
                  "expand": true,  // （待补充）
                  "id": 32400,  // 主键ID
                  "node_type": "menu",  // （待补充）
                  "org_fid": 32,  // （待补充）
                  "title": "系统配置",  // （待补充）
                }
              ]  // （待补充）
              "expand": true,  // （待补充）
              "id": 32,  // 主键ID
              "node_type": "dept",  // （待补充）
              "org_fid": 8,  // （待补充）
              "title": "软件开发",  // （待补充）
            }
          ]  // （待补充）
          "expand": true,  // （待补充）
          "id": 8,  // 主键ID
          "node_type": "dept",  // （待补充）
          "org_fid": 1,  // （待补充）
          "title": "研发部",  // （待补充）
        }
        {
          "children": [
            {
              "children": [
                {
                  "children": [
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000836,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33100,  // （待补充）
                          "title": "新增",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000835,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33100,  // （待补充）
                          "title": "删除",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000838,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33100,  // （待补充）
                          "title": "修改",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000837,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33100,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000852,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33100,  // （待补充）
                          "title": "系统菜单>按钮列表",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 33100,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 32800,  // （待补充）
                      "title": "系统菜单",  // （待补充）
                    }
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000831,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33000,  // （待补充）
                          "title": "新增",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000816,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33000,  // （待补充）
                          "title": "删除",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000830,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33000,  // （待补充）
                          "title": "修改",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000817,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33000,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 33000,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 32800,  // （待补充）
                      "title": "组织机构",  // （待补充）
                    }
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000819,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33200,  // （待补充）
                          "title": "新增",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000832,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33200,  // （待补充）
                          "title": "删除",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000821,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33200,  // （待补充）
                          "title": "修改",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000822,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33200,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001007,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33200,  // （待补充）
                          "title": "查询用户所有岗位",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 33200,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 32800,  // （待补充）
                      "title": "岗位成员",  // （待补充）
                    }
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000957,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 37000,  // （待补充）
                          "title": "新增",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001009,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 37000,  // （待补充）
                          "title": "删除",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000955,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 37000,  // （待补充）
                          "title": "修改",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000953,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 37000,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 37000,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 32800,  // （待补充）
                      "title": "用户管理",  // （待补充）
                    }
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000828,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33700,  // （待补充）
                          "title": "新增",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000833,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33700,  // （待补充）
                          "title": "删除",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000846,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33700,  // （待补充）
                          "title": "待分配权限",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000845,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33700,  // （待补充）
                          "title": "已分配权限",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 33700,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 32800,  // （待补充）
                      "title": "权限分配",  // （待补充）
                    }
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000834,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33400,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000848,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33400,  // （待补充）
                          "title": "用户已分配权限",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001000,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33400,  // （待补充）
                          "title": "模拟用户",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001001,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33400,  // （待补充）
                          "title": "查询用户所有岗位",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 33400,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 32800,  // （待补充）
                      "title": "权限分析",  // （待补充）
                    }
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000849,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33600,  // （待补充）
                          "title": "新增",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000850,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33600,  // （待补充）
                          "title": "删除",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000851,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33600,  // （待补充）
                          "title": "修改",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000844,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 33600,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 33600,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 32800,  // （待补充）
                      "title": "按钮设置",  // （待补充）
                    }
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001008,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 39600,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 39600,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 32800,  // （待补充）
                      "title": "审计操作",  // （待补充）
                    }
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001025,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40500,  // （待补充）
                          "title": "修改",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001026,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40500,  // （待补充）
                          "title": "工作流-获取当前步骤信息",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001027,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40500,  // （待补充）
                          "title": "工作流-操作动作(提交、退回)",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001028,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40500,  // （待补充）
                          "title": "保存",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001029,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40500,  // （待补充）
                          "title": "撤回",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001030,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40500,  // （待补充）
                          "title": "流程加签(前置)",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001031,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40500,  // （待补充）
                          "title": "待办流程查询",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001019,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40500,  // （待补充）
                          "title": "抄送/知会已读",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001150,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40500,  // （待补充）
                          "title": "抄送/知会",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 40500,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 32800,  // （待补充）
                      "title": "工作流审批-关联业务保存接口",  // （待补充）
                    }
                  ]  // （待补充）
                  "expand": true,  // （待补充）
                  "id": 32800,  // 主键ID
                  "node_type": "menu",  // （待补充）
                  "org_fid": 36,  // （待补充）
                  "title": "系统配置",  // （待补充）
                }
                {
                  "children": [
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000879,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 34800,  // （待补充）
                          "title": "新增",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000883,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 34800,  // （待补充）
                          "title": "删除",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000881,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 34800,  // （待补充）
                          "title": "修改",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000878,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 34800,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000882,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 34800,  // （待补充）
                          "title": "子查询",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 34800,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 34700,  // （待补充）
                      "title": "省份城市",  // （待补充）
                    }
                  ]  // （待补充）
                  "expand": true,  // （待补充）
                  "id": 34700,  // 主键ID
                  "node_type": "menu",  // （待补充）
                  "org_fid": 36,  // （待补充）
                  "title": "基础数据",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": true,  // （待补充）
                  "id": 38200,  // 主键ID
                  "node_type": "menu",  // （待补充）
                  "org_fid": 36,  // （待补充）
                  "title": "动态首页",  // （待补充）
                }
                {
                  "children": [
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000979,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 38400,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 38400,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 38300,  // （待补充）
                      "title": "销售小报表",  // （待补充）
                    }
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000980,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 38500,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 38500,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 38300,  // （待补充）
                      "title": "列车时刻表",  // （待补充）
                    }
                  ]  // （待补充）
                  "expand": true,  // （待补充）
                  "id": 38300,  // 主键ID
                  "node_type": "menu",  // （待补充）
                  "org_fid": 36,  // （待补充）
                  "title": "统计报表",  // （待补充）
                }
                {
                  "children": [
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000983,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 38700,  // （待补充）
                          "title": "新增",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000984,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 38700,  // （待补充）
                          "title": "删除",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000985,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 38700,  // （待补充）
                          "title": "修改",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000981,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 38700,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000986,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 38700,  // （待补充）
                          "title": "子查询",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 38700,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 38600,  // （待补充）
                      "title": "模板设计",  // （待补充）
                    }
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001142,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 39000,  // （待补充）
                          "title": "删除",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000993,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 39000,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000998,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 39000,  // （待补充）
                          "title": "子查询",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001021,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 39000,  // （待补充）
                          "title": "查询流程审批节点",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001022,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 39000,  // （待补充）
                          "title": "查询审批节点参与人",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001023,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 39000,  // （待补充）
                          "title": "干预流程",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 39000,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 38600,  // （待补充）
                      "title": "流程中心",  // （待补充）
                    }
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001043,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40900,  // （待补充）
                          "title": "新增",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001044,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40900,  // （待补充）
                          "title": "删除",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001045,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40900,  // （待补充）
                          "title": "修改",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001046,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 40900,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 40900,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 38600,  // （待补充）
                      "title": "首页待办排除人员",  // （待补充）
                    }
                  ]  // （待补充）
                  "expand": true,  // （待补充）
                  "id": 38600,  // 主键ID
                  "node_type": "menu",  // （待补充）
                  "org_fid": 36,  // （待补充）
                  "title": "工作流管理",  // （待补充）
                }
                {
                  "children": [
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000994,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 39200,  // （待补充）
                          "title": "新增",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000995,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 39200,  // （待补充）
                          "title": "删除",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000996,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 39200,  // （待补充）
                          "title": "修改",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9000997,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 39200,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 39200,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 39100,  // （待补充）
                      "title": "请假审批",  // （待补充）
                    }
                    {
                      "children": [
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001136,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 43800,  // （待补充）
                          "title": "新增",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001137,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 43800,  // （待补充）
                          "title": "删除",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001138,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 43800,  // （待补充）
                          "title": "修改",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001139,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 43800,  // （待补充）
                          "title": "查询",  // （待补充）
                        }
                        {
                          "children": [
                          ]  // （待补充）
                          "expand": false,  // （待补充）
                          "id": 9001140,  // 主键ID
                          "node_type": "button",  // （待补充）
                          "org_fid": 43800,  // （待补充）
                          "title": "子查询",  // （待补充）
                        }
                      ]  // （待补充）
                      "expand": false,  // （待补充）
                      "id": 43800,  // 主键ID
                      "node_type": "menu",  // （待补充）
                      "org_fid": 39100,  // （待补充）
                      "title": "采购合同",  // （待补充）
                    }
                  ]  // （待补充）
                  "expand": true,  // （待补充）
                  "id": 39100,  // 主键ID
                  "node_type": "menu",  // （待补充）
                  "org_fid": 36,  // （待补充）
                  "title": "业务审批",  // （待补充）
                }
              ]  // （待补充）
              "expand": true,  // （待补充）
              "id": 36,  // 主键ID
              "node_type": "dept",  // （待补充）
              "org_fid": 35,  // （待补充）
              "title": "超级管理员",  // （待补充）
            }
          ]  // （待补充）
          "expand": true,  // （待补充）
          "id": 35,  // 主键ID
          "node_type": "dept",  // （待补充）
          "org_fid": 1,  // （待补充）
          "title": "信息化中心",  // （待补充）
        }
        {
          "children": [
            {
              "children": [
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9000885,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 34400,  // （待补充）
                  "title": "子修改",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9000884,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 34400,  // （待补充）
                  "title": "子查询",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9000867,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 34400,  // （待补充）
                  "title": "用户token+动态菜单信息",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9000868,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 34400,  // （待补充）
                  "title": "用户>页面>按钮",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9000872,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 34400,  // （待补充）
                  "title": "组织机构",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9000871,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 34400,  // （待补充）
                  "title": "公共按钮列表",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9000987,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 34400,  // （待补充）
                  "title": "工作流-获取当前步骤信息",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9000988,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 34400,  // （待补充）
                  "title": "工作流-操作动作(提交、退回)",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001024,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 34400,  // （待补充）
                  "title": "搜索组织机构",  // （待补充）
                }
              ]  // （待补充）
              "expand": false,  // （待补充）
              "id": 34400,  // 主键ID
              "node_type": "menu",  // （待补充）
              "org_fid": 34300,  // （待补充）
              "title": "公共权限",  // （待补充）
            }
            {
              "children": [
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001032,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 40600,  // （待补充）
                  "title": "修改",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001033,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 40600,  // （待补充）
                  "title": "工作流-获取当前步骤信息",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001034,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 40600,  // （待补充）
                  "title": "工作流-操作动作(提交、退回)",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001035,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 40600,  // （待补充）
                  "title": "保存",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001036,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 40600,  // （待补充）
                  "title": "撤回",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001037,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 40600,  // （待补充）
                  "title": "流程加签(前置)",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001038,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 40600,  // （待补充）
                  "title": "待办流程查询",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001039,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 40600,  // （待补充）
                  "title": "抄送/知会已读",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001160,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 40600,  // （待补充）
                  "title": "抄送/知会",  // （待补充）
                }
              ]  // （待补充）
              "expand": false,  // （待补充）
              "id": 40600,  // 主键ID
              "node_type": "menu",  // （待补充）
              "org_fid": 34300,  // （待补充）
              "title": "工作流审批-关联业务保存接口",  // （待补充）
            }
          ]  // （待补充）
          "expand": true,  // （待补充）
          "id": 34300,  // 主键ID
          "node_type": "menu",  // （待补充）
          "org_fid": 1,  // （待补充）
          "title": "系统配置",  // （待补充）
        }
        {
          "children": [
            {
              "children": [
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001148,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 45600,  // （待补充）
                  "title": "查询",  // （待补充）
                }
              ]  // （待补充）
              "expand": false,  // （待补充）
              "id": 45600,  // 主键ID
              "node_type": "menu",  // （待补充）
              "org_fid": 45500,  // （待补充）
              "title": "销售小报表",  // （待补充）
            }
            {
              "children": [
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001149,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 45800,  // （待补充）
                  "title": "查询",  // （待补充）
                }
              ]  // （待补充）
              "expand": false,  // （待补充）
              "id": 45800,  // 主键ID
              "node_type": "menu",  // （待补充）
              "org_fid": 45500,  // （待补充）
              "title": "列车时刻表",  // （待补充）
            }
          ]  // （待补充）
          "expand": true,  // （待补充）
          "id": 45500,  // 主键ID
          "node_type": "menu",  // （待补充）
          "org_fid": 1,  // （待补充）
          "title": "统计报表",  // （待补充）
        }
        {
          "children": [
            {
              "children": [
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001040,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 40700,  // （待补充）
                  "title": "查询",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001041,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 40700,  // （待补充）
                  "title": "子查询",  // （待补充）
                }
                {
                  "children": [
                  ]  // （待补充）
                  "expand": false,  // （待补充）
                  "id": 9001042,  // 主键ID
                  "node_type": "button",  // （待补充）
                  "org_fid": 40700,  // （待补充）
                  "title": "待办流程查询",  // （待补充）
                }
              ]  // （待补充）
              "expand": false,  // （待补充）
              "id": 40700,  // 主键ID
              "node_type": "menu",  // （待补充）
              "org_fid": 40800,  // （待补充）
              "title": "流程中心",  // （待补充）
            }
          ]  // （待补充）
          "expand": true,  // （待补充）
          "id": 40800,  // 主键ID
          "node_type": "menu",  // （待补充）
          "org_fid": 1,  // （待补充）
          "title": "工作流管理",  // （待补充）
        }
      ]  // （待补充）
      "expand": true,  // （待补充）
      "id": 1,  // 主键ID
      "node_type": "dept",  // （待补充）
      "org_fid": 0,  // （待补充）
      "title": "上海xxxx股份有限公司",  // （待补充）
    }
  ]  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

<a id="get-admin-auth_analysis-user_with_vertical_post_name"></a>
### 接口名称：查询用户垂直岗位名称
GET  /admin/auth_analysis/user_with_vertical_post_name
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_id | int | query | 是 | 1 |  |

入参示例（query）：

```json
{
  "user_id": 1
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "data": {
      "user_id": 1,  // （待补充）
      "vertical_post": "上海xxxx股份有限公司/信息化中心/超级管理员|上海xxxx股份有限公司/研发部/软件开发",  // （待补充）
      "vertical_post_id": "0,1,35,36|0,1,8,32",  // （待补充）
    }  // 业务数据
    "count": 1,  // 总条数
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

<a id="post-admin-auth_analysis-moc_other_user"></a>
### 接口名称：模拟其他用户登录
POST  /admin/auth_analysis/moc_other_user
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| target_user_id | int | form-data | 否 | 1 |  |

入参示例（form-data）：

```json
{
  "target_user_id": 1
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

