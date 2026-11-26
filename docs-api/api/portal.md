# portal router.Static("/storage/img", "./storage/img")   /…

<a id="get-api-v1-portal-ws"></a>
### 接口名称：创建一个websocket,如果ws需要账号密码登录才能使用，就写在需要鉴权的分组，这里暂定是开放式…
GET  /api/v1/portal/ws
鉴权：无需 token        入参类型：query

入参：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| token | string | query | 是 | 示例内容 |  |

入参示例（query）：

```json
{
  "token": "示例内容"
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

<a id="get-api-v1-portal-news"></a>
### 接口名称：news 新闻列表
GET  /api/v1/portal/news
鉴权：无需 token        入参类型：query

入参：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| newsType | string | query | 是 | 示例内容 |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "newsType": "示例内容",
  "page": 1
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

