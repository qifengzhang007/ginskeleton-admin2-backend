# operate_log 操作审计日志

<a id="get-admin-operate_log-list"></a>
### 接口名称：查询（支持关键词模糊匹配：用户账号、url、form、body 参数）
GET  /admin/operate_log/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_name | string | query | 否 |  |  |
| url | string | query | 否 |  |  |
| params | string | query | 否 |  |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "page": 1,
  "params": "",
  "url": "",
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
        "body_params": "{\"action\":\"update\",\"avatar\":\"/public/storage/uploaded/2022_06/351b9dece2fb1021a4402b9e40a0ffce.jpg0\",\"fr_auth_organization_post_id\":\"4\",\"id\":\"3\",\"last_login_ip\":\"\",\"login_times\":\"0\",\"organization_post_name\":\"采购部\",\"pass\":\"***\",\"phone\":\"158xxxxx929\",\"real_name\":\"博士001\",\"remark\":\"更新资料9527\",\"status\":\"1\",\"user_name\":\"boshi\",\"wf_pre_proxy_user_id\":\"14\",\"wf_priority\":\"3\",\"wf_proxy_user_id\":\"0\",\"wf_proxy_user_name\":\"\"}",  // （待补充）
        "created_at": "2026-09-17 13:37:07",  // 创建时间
        "http_status": 200,  // （待补充）
        "id": 30,  // 主键ID
        "ip": "127.0.0.1",  // （待补充）
        "method": "POST",  // （待补充）
        "path": "/admin/users/edit",  // （待补充）
        "query_params": "",  // （待补充）
        "updated_at": "2026-09-17 13:37:07",  // 更新时间
        "user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/152.0.0.0 Safari/537.36",  // （待补充）
        "user_id": 1,  // （待补充）
        "user_name": "admin",  // 用户账号
      }
    ]  // 业务数据
    "count": 9,  // 总条数
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:48）

