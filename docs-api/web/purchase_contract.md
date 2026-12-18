# purchase_contract 采购合同（主表+明细子表） - 业务审批表单

<a id="get-admin-purchase_contract-list"></a>
### 接口名称：查询采购合同列表
GET  /admin/purchase_contract/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| title | string | query | 否 |  |  |
| type | int | query | 是 | 1 |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "page": 1,
  "title": "",
  "type": 1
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
        "approve_cur_node": "wf_stop",  // 当前审批节点
        "approve_no": "wf-PurchaseContractForm-2026-0000005",  // 审批编号（工作流流程编号）
        "children": null,  // 合同明细子表数据（tb_purchase_contract_detail 列表）
        "created_at": "2026-11-10 13:50:37",  // 创建时间
        "detail_counts": 1,  // 合同明细条数
        "file_path": "",  // 合同附件存储路径
        "fk_users_id_draft": 1,  // 合同起草人id（外键 tb_users.id）
        "fk_users_id_draft_name": "管理员",  // 合同起草人姓名
        "form_id_uuid": "8",  // 业务表单主键ID（id 的字符串形式，供工作流追踪关联）
        "form_page_code": "PurchaseContractForm",  // 表单页面编码（工作流追踪使用，示例：PurchaseContractForm）
        "id": 8,  // 主键ID
        "part_a_company": "xxxx科技公司",  // 甲方公司名称
        "remark": "测试数据",  // 备注
        "status": 4,  // 状态
        "status_name": "审批完成",  // 状态名称——1=创建;2=审批中;3=被退回;4=审批完成;999=流程中止
        "summary": "测试数据",  // 合同摘要
        "title": "开发测试-20261110-001",  // 合同标题
        "total_money": 5999,  // 合同总金额
        "type": 1,  // 合同类型——1=固定资产合同;2=无形资产合同(软件类);3=框架协议合同
        "type_name": "固定资产合同",  // 合同类型名称（由 type 映射：固定资产合同/无形资产合同(软件类)/框架协议合同）
        "updated_at": "2026-11-10 16:30:09",  // 更新时间
        "wf_commit_user_id": 1,  // 工作流提交用户id
        "wf_commit_user_info": "上海xxxx股份有限公司 / 信息化中心/ 管理员",  // 工作流提交用户信息（组织机构/部门/姓名）
        "wf_is_started": 1,  // 工作流是否已启动——1=已启动;0=未启动
      }
    ]  // 业务数据
    "count": 3,  // 总条数
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:48）

<a id="post-admin-purchase_contract-create"></a>
### 接口名称：新增 + 开启操作审计日志
POST  /admin/purchase_contract/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - json - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| action | string | json | 是 | 示例内容 |  |
| id | float64 | json | 是 | 1 |  |
| title | string | json | 是 | 示例内容 |  |
| fk_users_id_draft | int | json | 是 | 1 |  |
| type | int | json | 是 | 1 |  |
| part_a_company | string | json | 是 | 示例内容 |  |
| total_money | float64 | json | 否 | 0 |  |
| summary | string | json | 否 |  |  |
| file_path | string | json | 否 |  |  |
| remark | string | json | 否 |  |  |
| wf_commit_user_id | int | json | 否 | 0 |  |
| wf_commit_user_info | string | json | 否 |  |  |
| children | object[] | json | 否 | [{...}] |  |
| children[].id | int64 | json | 否 | 0 |  |
| children[].fk_purchase_contract_id | int | json | 否 | 0 |  |
| children[].name | string | json | 是 | 示例内容 |  |
| children[].spec | string | json | 否 |  |  |
| children[].num | int | json | 是 | 1 |  |
| children[].price | float64 | json | 否 | 0 |  |
| children[].total | float64 | json | 否 | 0 |  |
| children[].remark | string | json | 否 |  |  |
| children[].created_at | string | json | 否 |  |  |
| children[].updated_at | string | json | 否 |  |  |
| children_deleted_ids | string | json | 否 |  |  |

入参示例（json）：

```json
{
  "action": "示例内容",
  "children": [
    {
      "created_at": "",
      "fk_purchase_contract_id": 0,
      "id": 0,
      "name": "示例内容",
      "num": 1,
      "price": 0,
      "remark": "",
      "spec": "",
      "total": 0,
      "updated_at": ""
    }
  ],
  "children_deleted_ids": "",
  "file_path": "",
  "fk_users_id_draft": 1,
  "id": 1,
  "part_a_company": "示例内容",
  "remark": "",
  "summary": "",
  "title": "示例内容",
  "total_money": 0,
  "type": 1,
  "wf_commit_user_id": 0,
  "wf_commit_user_info": ""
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

<a id="post-admin-purchase_contract-edit"></a>
### 接口名称：更新 + 开启操作审计日志
POST  /admin/purchase_contract/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - json - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| action | string | json | 是 | 示例内容 |  |
| id | float64 | json | 是 | 1 |  |
| title | string | json | 是 | 示例内容 |  |
| fk_users_id_draft | int | json | 是 | 1 |  |
| type | int | json | 是 | 1 |  |
| part_a_company | string | json | 是 | 示例内容 |  |
| total_money | float64 | json | 否 | 0 |  |
| summary | string | json | 否 |  |  |
| file_path | string | json | 否 |  |  |
| remark | string | json | 否 |  |  |
| wf_commit_user_id | int | json | 否 | 0 |  |
| wf_commit_user_info | string | json | 否 |  |  |
| children | object[] | json | 否 | [{...}] |  |
| children[].id | int64 | json | 否 | 0 |  |
| children[].fk_purchase_contract_id | int | json | 否 | 0 |  |
| children[].name | string | json | 是 | 示例内容 |  |
| children[].spec | string | json | 否 |  |  |
| children[].num | int | json | 是 | 1 |  |
| children[].price | float64 | json | 否 | 0 |  |
| children[].total | float64 | json | 否 | 0 |  |
| children[].remark | string | json | 否 |  |  |
| children[].created_at | string | json | 否 |  |  |
| children[].updated_at | string | json | 否 |  |  |
| children_deleted_ids | string | json | 否 |  |  |

入参示例（json）：

```json
{
  "action": "示例内容",
  "children": [
    {
      "created_at": "",
      "fk_purchase_contract_id": 0,
      "id": 0,
      "name": "示例内容",
      "num": 1,
      "price": 0,
      "remark": "",
      "spec": "",
      "total": 0,
      "updated_at": ""
    }
  ],
  "children_deleted_ids": "",
  "file_path": "",
  "fk_users_id_draft": 1,
  "id": 1,
  "part_a_company": "示例内容",
  "remark": "",
  "summary": "",
  "title": "示例内容",
  "total_money": 0,
  "type": 1,
  "wf_commit_user_id": 0,
  "wf_commit_user_info": ""
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "id": 84,  // 主键ID
  }  // 业务数据
}
```

出参来源：统一模板（审批业务表单 edit 接口，未真实执行）

<a id="post-admin-purchase_contract-destroy"></a>
### 接口名称：批量删除 + 开启操作审计日志
POST  /admin/purchase_contract/destroy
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

<a id="get-admin-purchase_contract-children_list"></a>
### 接口名称：根据主表id查询明细子表数据
GET  /admin/purchase_contract/children_list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| fk_purchase_contract_id | int | query | 是 | 1 |  |

入参示例（query）：

```json
{
  "fk_purchase_contract_id": 1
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
        "created_at": "2026-11-02 22:17:39",  // 创建时间
        "fk_purchase_contract_id": 1,  // 主表id（tb_purchase_contract.id）
        "id": 1,  // 主键ID
        "name": "xxx电子设备-显示器",  // 合同标的名称
        "num": 1,  // 数量
        "price": 1999,  // 单价(元)
        "remark": "",  // 备注
        "spec": "台",  // 规格
        "total": 1999,  // 小计价格
        "updated_at": "2026-11-03 15:59:05",  // 更新时间
      }
      {
        // 数组数据仅保留 1 条示例
      }
    ]  // 业务数据
    "count": 5,  // 总条数
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:48）

