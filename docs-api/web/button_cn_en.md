# button_cn_en 按钮公共模块

<a id="get-admin-button_cn_en-list"></a>
### 接口名称：查询按钮公共模块列表
GET  /admin/button_cn_en/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| key_word | string | query | 否 |  |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "key_word": "",
  "limit": 1,
  "page": 1
}
```

出参：

（未获取出参）

出参来源：未采样（web 服务未启动或请求失败）

