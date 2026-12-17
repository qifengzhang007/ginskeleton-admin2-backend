# thrid_report_url 第三方外部报表请求的地址-鉴权校验路由

<a id="post-admin-thrid_report_url-is_allow_visitor"></a>
### 接口名称：凡是能通过token校验+报表请求地址校验的，说明用户有权限访问该报表
POST  /admin/thrid_report_url/is_allow_visitor
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

无参数验证器（直接调用控制器，无表单参数定义）

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

