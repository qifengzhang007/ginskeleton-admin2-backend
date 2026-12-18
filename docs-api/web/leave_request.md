# leave_request 请假业务审批表单

<a id="get-admin-leave_request-list"></a>
### 接口名称：查询
GET  /admin/leave_request/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| title | string | query | 否 |  |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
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
        "approve_cur_node": "",  // 当前审批节点
        "approve_no": "wf-LeaveRequestForm-2026-0000107",  // 审批编号（工作流流程编号）
        "created_at": "2026-12-18 09:53:02",  // 创建时间
        "end_datetime": "2026-12-19 00:00:00",  // 请假截止时间
        "form_id_uuid": "93",  // 业务表单主键ID（id 的字符串形式，供工作流追踪关联）
        "form_page_code": "LeaveRequestForm",  // 表单页面编码（工作流追踪使用，示例：LeaveRequestForm）
        "id": 93,  // 主键ID
        "reason": "开发测试2261218-003",  // 请假事由
        "remark": "开发测试2261218-003",  // 备注
        "request_range": 24,  // 请假时长（小时）
        "start_datetime": "2026-12-18 00:00:00",  // 请假开始时间
        "status": 0,  // 状态
        "status_name": "未定义(未知状态)",  // 状态名称——1=创建;2=审批中;3=被退回;4=审批完成;999=流程中止
        "title": "开发测试2261218-003",  // 请假流程标题
        "type": 1,  // 请假类型——1=事假;2=病假;3=调休;4=年假;5=产假
        "type_name": "事假",  // 请假类型名称（由 type 映射：事假/病假/调休/年假/产假）
        "updated_at": "2026-12-18 09:53:33",  // 更新时间
        "wf_commit_user_id": 1,  // 工作流提交用户id
        "wf_commit_user_info": "上海xxxx股份有限公司 / 信息化中心/ 管理员",  // 工作流提交用户信息（组织机构/部门/姓名）
        "wf_is_started": 1,  // 工作流是否已启动——1=已启动;0=未启动
      }
    ]  // 业务数据
    "count": 14,  // 总条数
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:48）

<a id="post-admin-leave_request-create"></a>
### 接口名称：新增
POST  /admin/leave_request/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| action | string | form-data | 是 | 示例内容 |  |
| id | float64 | form-data | 是 | 1 |  |
| title | string | form-data | 是 | 示例内容 |  |
| type | int | form-data | 是 | 1 |  |
| status | int | form-data | 否 | 0 |  |
| start_datetime | string | form-data | 是 | 示例内容 |  |
| end_datetime | string | form-data | 是 | 示例内容 |  |
| request_range | float64 | form-data | 是 | 1 |  |
| reason | string | form-data | 是 | 示例内容 |  |
| remark | string | form-data | 否 |  |  |
| form_page_code | string | form-data | 否 |  |  |
| approve_no | string | form-data | 否 |  |  |
| approve_cur_node | string | form-data | 否 |  |  |
| wf_is_started | int | form-data | 否 | 0 |  |
| wf_commit_user_id | int | form-data | 否 | 0 |  |
| wf_commit_user_info | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "action": "示例内容",
  "approve_cur_node": "",
  "approve_no": "",
  "end_datetime": "示例内容",
  "form_page_code": "",
  "id": 1,
  "reason": "示例内容",
  "remark": "",
  "request_range": 1,
  "start_datetime": "示例内容",
  "status": 0,
  "title": "示例内容",
  "type": 1,
  "wf_commit_user_id": 0,
  "wf_commit_user_info": "",
  "wf_is_started": 0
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

<a id="post-admin-leave_request-edit"></a>
### 接口名称：更新
POST  /admin/leave_request/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| action | string | form-data | 是 | 示例内容 |  |
| id | float64 | form-data | 是 | 1 |  |
| title | string | form-data | 是 | 示例内容 |  |
| type | int | form-data | 是 | 1 |  |
| status | int | form-data | 否 | 0 |  |
| start_datetime | string | form-data | 是 | 示例内容 |  |
| end_datetime | string | form-data | 是 | 示例内容 |  |
| request_range | float64 | form-data | 是 | 1 |  |
| reason | string | form-data | 是 | 示例内容 |  |
| remark | string | form-data | 否 |  |  |
| form_page_code | string | form-data | 否 |  |  |
| approve_no | string | form-data | 否 |  |  |
| approve_cur_node | string | form-data | 否 |  |  |
| wf_is_started | int | form-data | 否 | 0 |  |
| wf_commit_user_id | int | form-data | 否 | 0 |  |
| wf_commit_user_info | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "action": "示例内容",
  "approve_cur_node": "",
  "approve_no": "",
  "end_datetime": "示例内容",
  "form_page_code": "",
  "id": 1,
  "reason": "示例内容",
  "remark": "",
  "request_range": 1,
  "start_datetime": "示例内容",
  "status": 0,
  "title": "示例内容",
  "type": 1,
  "wf_commit_user_id": 0,
  "wf_commit_user_info": "",
  "wf_is_started": 0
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

<a id="post-admin-leave_request-destroy"></a>
### 接口名称：删除
POST  /admin/leave_request/destroy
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

