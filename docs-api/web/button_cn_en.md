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

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "data": [
      {
        "allow_method": "POST",  // （待补充）
        "cn_name": "新增",  // （待补充）
        "color": "",  // （待补充）
        "created_at": "2021-01-28 09:45:50",  // 创建时间
        "en_name": "insert",  // （待补充）
        "id": 1,  // 主键ID
        "remark": "备注信息002-测试123456·····  测试21998",  // 备注
        "status": 0,  // 状态
        "updated_at": "2026-10-31 12:27:44",  // 更新时间
      }
    ]  // 业务数据
    "count": 34,  // 总条数
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-18 10:47:47）

