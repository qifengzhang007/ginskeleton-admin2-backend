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

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

