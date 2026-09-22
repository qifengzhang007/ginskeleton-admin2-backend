---
name: 后端api接口开发、api接口调用链追踪
description: 当用户需要开发后端接口，或者修改、升级接口功能，请通过本文档提供的信息，可以快速锁定具体的接口调用链代码。
---

# 1、api接口调用链追踪
接口通过浏览器访问以后的执行顺序：api路由 ->表单参数验证器 -> 控制器 ->  model层、[service层]，按照这个顺序可以快速锁定具体的接口调用链代码。
```code
// 一次 request ——> 一次 response 的核心节点调用链如下：
//1.简单场景
 api路由 ->表单参数验证器 -> 控制器 -> model层返回结果 ——> 控制器响应。

2.稍微复杂场景
 api路由 ->表单参数验证器 -> 控制器 -> model层返回结果 ——> service层二次加工处理mode结果——> 控制器响应。

3.请参考具体示例代码，routers\web.go 中的代码：
users.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"UserList"))  // 路由定义
↓ ↓ ↓
（路径：app\http\validator\common\register_validator\web_register_validator.go）  // 验证器注册
key = consts.ValidatorPrefix + "UserList"  // 注册查询接口的参数验证器
containers.Set(key, users.List{})

key = consts.ValidatorPrefix + "UserCreate" // 注册新增接口的参数验证器
containers.Set(key, users.Create{})

↓ ↓ ↓
app\http\validator\web\users\create.go  // 验证器定义
↓ ↓ ↓
app\http\controller\web\users_controller.go  // 控制器定义
↓ ↓ ↓
app\model\users\users.go // model层定义，操作数据库，例如：curd等。
```

# 2、新开发api接口以及后续的修改、优化
实际开发接口时，和接口访问顺序是相反的，即：数据库创建表 -> model层定义 -> 控制器定义、[service层定义]-> 验证器定义 -> 路由组、api接口定义.
2.1 ## 开发新的业务接口前，必须确保数据存储相关的表是否存在。
```db-table
// 请使用 mcp dbx 连接数据库，查询本项目配置的数据库信息,参见 config\gorm_v2.yml。
 1、首先根据用户的需求，将功能点拆分成多个维度，每个维度对应一个字段，将业务模型化以后，检查相关的业务表是否在数据库中存在，如果不存在，需要反馈给用户，展示即将创建的业务表名称，字段结构信息，等待用户确认，确认后通过 dbx 执行创建命令。
 2、创建数据库表时，关键字段说明：
  - id  int 主键，自增，唯一标识数据记录，必须存在。
  - // 业务字段省略....
  - fk_user_id  int 外键字段，fk_表名_id 这种格式用于关联其他表的主键字段，例如：fk_user_id 关联用户表的 id 字段。
  - status  int 状态字段，默认值 1，对于status、type等可能只有几个有限值的字段，需要继续追问用户，是否存在有限的值(10个以内),那么在注释中说明所有有限值的意义，sql查询时，使用 case when 语句处理。
  - remark  varchar(255) 备注字段，必须存在。
  - created_at  datetime 创建时间，默认值 CURRENT_TIMESTAMP，必须存在。
  - updated_at  datetime 更新时间，默认值 CURRENT_TIMESTAMP，必须存在。

```

 