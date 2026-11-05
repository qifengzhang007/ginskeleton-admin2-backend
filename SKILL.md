---
name: 后端api新接口开发、api接口调用链追踪
description: 当用户需要新开发后端api接口，或者修改、升级已有api接口功能，请通过本文档提供的信息，可以快速锁定具体的接口调用链代码。
---

# 1、api接口调用链追踪/查看、修改、优化等，快速定位代码调用链
接口通过浏览器访问以后的执行顺序： 
(请求)api路由 -> 表单参数验证器 -> 控制器(调度作用) ->  model层(操作数据库)、[service层(二次加工处理mode结果)]——>控制器响应。
按照以上顺序可以快速追踪具体的接口调用链代码。
一次 request ——> response 的核心节点调用链示例如下：
```code
//1.简单场景
 api路由 ->表单参数验证器（包含参数验证器的注册、定义语法） -> 控制器 -> model层返回结果 ——> 控制器响应。

2.稍微复杂场景
 api路由 ->表单参数验证器 -> 控制器 -> model层返回结果 ——> service层二次加工处理mode结果——> 控制器响应。

3.以简单场景为例(查询用户列表接口)，请参考具体示例代码，routers\web.go 中的代码：
users := backend.Group("users"){  // 创建业务模块的路有分组
  users.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"UserList"))  // 路由定义
}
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
app\model\users\users.go // model层定义，操作数据库，例如：curd 操作对接数据库表等。
```

# 2、开发一个新的api接口全链路过程
实际开发新的业务接口时，和接口通过浏览器访问接口的顺序是相反的，即：首先在数据库创建业务模型表(单个或者主表+子表结构以及多个有关联的表等) -> model层定义 -> 控制器定义、[service层定义]-> 验证器定义、验证器注册 -> 路由组、api接口定义.
## 2.1 数据库构建业务模型表
开发新的业务接口前，必须花费更多时间收集核心需求(业务主体功能)、细节(字段)，根据场景抽象为数据库单表、主表+子表或者多个有关联的数据库表等，构建兼容性较大的底层数据库表结构，以便支撑后续的业务功能扩展，具体步骤请参考如下方案：
```db-table
// 请使用 mcp dbx 连接数据库，查询本项目配置的数据库信息,参见 项目根目录(go.mod所在目录)/config/gorm_v2.yml。
 1、首先根据用户的需求，从功能点梳理出主要的业务模块,然后将业务拆分成多个维度(字段),将业务模型化以后，检查相关的业务表是否在数据库中存在，如果不存在，需要反馈给用户，展示即将创建的业务表模型结构(单表、主表+子表结构、多个有关联的表等)、名称，字段结构信息，等待用户确认，确认后通过mcp dbx 连接到数据库，执行创建命令。
 2、创建数据库表时，包含的字段以及其字段含义说明：
 // 创建的数据库表，引擎为 InnoDB，字符集为 utf8mb4，排序规则为 utf8mb4_unicode_ci。
 // 业务字段示例介绍
  - id  int 主键，自增，唯一标识数据记录，必须包含。
  - fk_user_id  int 外键字段，非必须包含字段，fk_表名_id 这种格式用于关联其他表的主键字段，例如：fk_user_id 关联用户表(tb_users)的 id 字段，sql查询时，语法参考：select fk_user_id,fk_user_name(外键对应的中文名)...from  表，外键对应的中文名一般在关联表(tb_users)中找name、title等字段。
  - status  int 状态字段，必续包含字段，默认值 1，对于status、type 等非外键字段，没有直接引用的其他数据表的数据，一般都是有限的枚举值字段，在创建数据库表时，定义了具体的枚举值，例如：1|正常;0|禁止...等有限的值，sql查询时通过 select status,status_name(枚举字段的中文名)...from  表将枚举值映射出中文，枚举字段使用 case when 字段值匹配 status值，为字段 status_name 显示中文。
  - remark  varchar(512) 备注字段，必须包含字段。
  - created_at  datetime 创建时间，默认值 CURRENT_TIMESTAMP，必须包含。
  - updated_at  datetime 更新时间，默认值 CURRENT_TIMESTAMP，必须包含。

 // 如果创建的业务表需要被流程审批，那么还必须包含以下字段
  form_page_code       VARCHAR(64)   COLLATE UTF8MB4_UNICODE_CI  DEFAULT ''   COMMENT '工作流追踪时需要',
  approve_no           VARCHAR(64)   COLLATE UTF8MB4_UNICODE_CI  DEFAULT ''   COMMENT '审批编号',
  approve_cur_node     VARCHAR(64)   COLLATE UTF8MB4_UNICODE_CI  DEFAULT ''   COMMENT '当前节点',
  wf_is_started        INT           DEFAULT 0         COMMENT '工作流书否已经开始——主要解决开始节点保存后，界面仍然那需要显示启动文字',
  wf_commit_user_id    INT           DEFAULT 0        COMMENT '工作流提交用户id',
  wf_commit_user_info  VARCHAR(128)  COLLATE UTF8MB4_UNICODE_CI  DEFAULT ''   COMMENT '工作流提交用户信息' 

```
## 2.2 程序代码 model 层对接数据库表实现基本的curd代码
```model
  //  moddel层代码，包含数据库表的模型定义，是一个业务的核心，也是一个业务基于 curd 开始构建起业务功能支撑最复杂的地方所在。
  //  创建业务model层代码时，不同场景可以参考不同的已有示例代码：

  **不含流程审批功能的model层curd代码：**
  //简单场景(一般只有一个表)，请参考按钮表的 curd 接口示例代码文件：
  // 按钮表的curd —— app\model\button_cn_en.go .
  // 用户表的curd以及其他接口功能 —— app\model\users\users.go 、*.go 等文件.

  // 复杂场景(不含流程审批功能) —— 业务表是主表、子表结构，相关的示例代码请参考：
  // 系统菜单 —— app\model\demo_table_sub_table\*.go

  //复杂场景 —— 数据需要树形结构+页面分成左右两个区域展示，相关的示例代码请参考：
  //省份城市表 —— app\model\province_city\province_city.go

  // 复杂场景 —— 多表关联，当数据出现多对多，就需要中间表建立起关联关系，相关的示例代码请参考：
  // 岗位成员表 —— app\model\position_member\position_member.go

  **含流程审批功能的model层curd代码：**
  // 简单场景——请假流程—— 业务核心表是单张表结构，相关的示例代码请参考：app\model\leave_request_wf\*.go
  // 复杂场景——采购合同—— 业务核心表是主表、子表结构，相关的示例代码请参考：app\model\purchase_contract\*.go


  // 以上model层代码，需要结合 model——>控制器——>参数验证器注册、参数验证器定义->路由定义等 调用链，可以阅读到更加详细的业务逻辑调用流程以及接收前端提交的参数结构信息。

  最后，简要总结：
  1、创建业务model层代码，请按照示例：app\model\xxxx\curd.go 、data_type.go(定义需要的复杂数据类型)。
  curd 接口函数基本都是固定的，推荐使用的函数名：
  counts  // 根据查询参数统计数据记录总数
  List  // 根据查询参数(查询参数请弹出对话框推荐一些字段，让用户自行指定)、分页参数查询数据列表
  InsertData // 新增数据
  UpdateData // 更新数据
  Destroy  //(需要支持按照表ids批量删除)，其他功能的函数都是在curd函数之外根据实际需求不断扩展即可。
  操作业务表的 curd sql代码，如果比较简单，优先使用gorm的组装语法，复杂sql操作优先使用原生sql语句，结合参数占位符号(？)传递参数。
 
  2、本项目已经集成的model代码层对接数据库表，更多示例代码参考：app\model\* 目录下的代码,实际编写代码时，需要根据业务需求、已经集成的代码语法、书写方式，综合提炼新的代码书写方式，灵活应对不同的业务场景，不同的业务场景实际需要处理的功能点肯定和系统已经集成的代码总是有差异，因此每个业务model总是不断需要结合以后示例代码，提炼，加工、优化出最适合的新业务代码。
  3、所有的规则都是一个基线参考功能，实际开发首先请结合已有参考示例，保证代码总体风格的一致性，最重要的基于已经集成的代码，更加灵活书写代码应对不同的业务场景，只有做到吸收已有代码，优化已有代码，才能不断超越已有代码。

```
## 2.3 控制器调用model层代码
在本项目中，控制器(control)层属于轻量级的，它的定位是调度器，主要的核心功能是负责收集参数，简单加工、转换参数,调度数据的去向、响应客户端,控制器可能直接调用model,使数据持久化到数据库，或者请求service层的数据二次处理、第三方接口数据收集，综合一个结果，再调用model层(也有可能由service层调度mode返回一个最终结果)，实现数据持久化，最终向客户端响应结果。

 ```ctrl
 // 简单场景的控制器，就是收集客户端请求参数，直接调用model层函数即可。
 // 例如按钮表的curd接口控制器层代码：app\http\controller\web\auth\button.go

  // 复杂场景的控制器，例如菜单分配接口控制器层代码，由于从model查询的数据需要继续做二次树形化处理，因此将数据转换逻辑封装在service层。
  // 参考示例代码文件：app\http\controller\web\auth\menu_assign_controller.go

  // 上传文件控制器层代码，控制器永远做轻量级的代码调度作用，被上传的文件存储处理逻辑封装在service层。
  // 参考代码： app\http\controller\web\upload_controller.go

  // 简要总结：
  // 控制器更多是一个调度角色，必须轻量级书写代码，复杂业务逻辑拆分到model层、service层。
  // 系统已经集成的控制器层代码位置：app\http\controller\* ,新需求书写代码时，请参考已集成代码书写方式，请更加灵活书写新的业务场景的代码。

  ```

## 2.4 参数验证器代码定义、注册
负责用户请求的表单数校验功能。
```code

// 简单场景的参数验证器，前端提交的字段比较少，没有层级嵌套，前端按照 form-data 格式提交，后端也按照 form-data 格式接收。
// 例如按钮的curd接口请求 —— app\http\validator\web\auth\button\*.go 

// 复杂场景的参数验证器，前端提交的数据存在层级嵌套，前端按照 json 格式提交，后端也按照 json 格式接收。
// 例如菜单管理的curd接口请求 —— app\http\validator\web\auth\system_menu\*.go

// 其他比较常见的参数验证器：
// 例如用户接口 —— app\http\validator\web\users\*.go

// 以上参数验证器代码书写完毕，请记得及时注册：
// 注册文件：app\http\validator\common\register_validator\*.go,
// routes/web 分组的路由注册地址：app\http\validator\common\register_validator\web_register_validator.go
// routes/api 分组的路由注册地址：app\http\validator\common\register_validator\api_register_validator.go

// 参数字段验证器更多语法请通过 mcp context7查询：https://www.yuque.com/xiaofensinixidaouxiang/bkfhct/av4hoe、github.com/go-playground/validator/v10 文档。

```

## 2.5 路由组、路由接口定义
面向客户端的路由定义，负责将客户端请求分发到对应的参数验证器函数上。
```code

// 路由定义比较简单，请参考用户(users)接口相关的路由定义代码。
// routers\web.go 中的 users 部分，示例代码：

		// 【需要token】中间件验证的路由
		backend.Use(authorization.CheckTokenAuth(), authorization.CheckCasbinAuth())
		{
			// 用户组路由
			users := backend.Group("users")
			{
				// 查询 ，这里的验证器直接从容器获取，是因为程序启动时，将验证器注册在了容器，具体代码位置：app\http\validator\common\register_validator\web_register_validator.go
				users.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"UserList"))
				// 新增 + 开启操作审计日志
				users.POST("create", operate_log.RecordOperate(), validatorFactory.Create(consts.ValidatorPrefix+"UserCreate"))
				// 更新 + 开启操作审计日志
				users.POST("edit", operate_log.RecordOperate(), validatorFactory.Create(consts.ValidatorPrefix+"UserEdit"))
				// 删除 + 开启操作审计日志
				users.POST("destroy", operate_log.RecordOperate(), validatorFactory.Create(consts.ValidatorPrefix+"UserDestroy"))
        // curd之外的其他接口属于扩展，需要根据实际业务再定义

			}

      // 其他接口路由定义省略
    }

```

# 3、检查新开发的api接口是否闭环
当新的api接口代码开发完毕，请按照本文档"1、api接口调用链追踪、修改、优化等，快速定位代码调用链"规定的顺序检查链路是否闭环。

# 4、结果反馈与接口数据输出
4.1、新业务api接口开发完毕后，以表格的形式反馈编写完毕的api接口代码相关的文件路径，以及是否全部通过了语法、调用链检查。  
4.2、示例格式：
- 本次新编写的业务api接口名称： XXXX 业务 curd 接口.

|文件类型 | 文件路径 | 是否通过语法检查 |
| --- | --- | --- |
|model层| app\model\xxxx\curd.go、data_type.go 等| ✅️ |
|ctrl层| app\http\controller\web\xxxx\xxxx_ctrl.go | ✅️ |
|非必须存在的[service层]| app\service\xxxx\xxxx_service.go |  ✅️ |
|参数验证器定义| app\http\validator\web\xxxx\*.go 、data_type.go等| ✅️ |
|参数验证器注册| app\http\validator\common\register_validator\web_register_validator.go、api_register_validator.go等,请根据api接口具体在哪个 routes\web、api分组中，分别在对应的注册文件中注册| ✅️ |
|路由分组、api接口定义| routers\web.go、 api.go、grpc.go 等| ✅️ |

- 本次新开发api接口列表，以用户(users)接口相关的示例代码：

|请求方式 | api接口路径 | 是否通过语法检查 |
| --- | --- | --- |
|GET| /admin/users/list | ✅️ |
|POST| /admin/users/create | ✅️ |
|POST| /admin/users/edit | ✅️ |
|POST| /admin/users/destroy | ✅️ |

4.3 输出前端请求接口时所需要的js文件接口内容
为了前端 SKILL 更加友好识别后端接口的入参、输出结果，请按照如下模板输出前端接口所需要的接口定义js文件内容，用户只需要复制到前端接口目录，即可被前端项目识别，调用。
以采购合同接口(purchase_contract)为例，建议前端接口文件名：purchase_contract.js。

```feonted-api-template.js
import axios from '@/libs/api_request'  // 固定导入的前端 axios 基础功能包

// list-查询接口输入参数：
/**
{
"title":"",  // 合同标题
"type":-1,  // -1：所有合同类型，其他枚举值合同类型：1|固定资产合同；2|无形资产合同(软件类)；3|框架协议合同
"page":1,  // 页码
"limit":20  // 每页数量，默认20条
}
 */
export const list = (params) => {
    return axios.get('/purchase_contract/list', params)
}
// list-查询接口后台输出数据：
/**
{
  "code": 200,
  "msg": "Success",
  "data": {
    "count": 12,
    "data": [
      {
        "id": 3,
        "created_at": "2026-10-31 10:20:11",
        "updated_at": "2026-10-31 10:20:11",
        "title": "2026年度服务器采购合同",
        "fk_users_id_draft": 1,
        "type": 1,
        "part_a_company": "XX科技有限公司",
        "total_money": 128000.00,
        "summary": "采购机架式服务器4台",
        "file_path": "/public/uploads/20261031/contract_3.pdf",
        "remark": "",
        "fk_users_id_draft_name": "admin",
        "type_name": "固定资产合同",
        "detail_counts": 4
      }
    ]
  }
}
 */

// 如果涉及到子表接口查询，那么需要定义子表数据查询接口，如果只有单表业务就不需要定义子表查询接口
// childrenList-子表查询接口输入参数：
/**
{
  "fk_purchase_contract_id": 3
}
export const childrenList = (fk_purchase_contract_id) => {
    return axios.get('/purchase_contract/children_list', {"fk_purchase_contract_id": fk_purchase_contract_id})
}
// childrenList-子表查询接口后台输出数据：
/**
{
  "code": 200,
  "msg": "Success",
  "data": {
    "count": 2,
    "data": [
      {
        "id": 7,
        "fk_purchase_contract_id": 3,
        "name": "机架式服务器",
        "spec": "2U/64G/2*1T SSD",
        "num": 4,
        "price": 30000.00,
        "total": 120000.00,
        "remark": ""
      }
    ]
  }
}
 */


// create-新增接口输入参数：
//如果是单表业务，新增数据时，前端提交函数为 axios.post，前端提交数据时会按照content-type:application/x-www-form-urlencoded提交。
//如果是主表+子表业务，前端提交函数为 axios.post_raw，前端提交数据时会按照content-type:application/json; charset=utf-8 提交。
/**
{
  "title": "2026年度服务器采购合同",
  "fk_users_id_draft": 1,
  "type": 1,
  "part_a_company": "XX科技有限公司",
  "total_money": 128000,
  "summary": "采购机架式服务器4台",
  "file_path": "/public/uploads/20261031/contract_3.pdf",
  "remark": "含三年维保",
  "children": [
    {
      "name": "机架式服务器",
      "spec": "2U/64G/2*1T SSD",
      "num": 4,
      "price": 30000,
      "total": 120000,
      "remark": ""
    }
  ]
}
 */
export const create = (data) => {
    return axios.post_raw('/purchase_contract/create', data)
}
// create-新增接口后台输出数据：
/**
{
  "code": 200,
  "msg": "Success",
  "data": ""
}
*/

// edit-编辑/修改接口输入参数：
//如果是单表业务，编辑数据时，前端提交函数为 axios.post，前端提交数据时会按照content-type:application/x-www-form-urlencoded提交。
//如果是主表+子表业务，编辑数据时，前端提交函数为 axios.post_raw，前端提交数据时会按照content-type:application/json; charset=utf-8 提交。
/**
{
  "id": 3,
  "title": "2026年度服务器采购合同(修订)",
  "fk_users_id_draft": 1,
  "type": 1,
  "part_a_company": "XX科技有限公司",
  "total_money": 135000,
  "summary": "采购机架式服务器4台+交换机1台",
  "file_path": "/public/uploads/20261031/contract_3_v2.pdf",
  "remark": "",
  "children_deleted_ids": "9,10",
  "children": [
    {
      "id": 7,
      "fk_purchase_contract_id": 3,
      "name": "机架式服务器",
      "spec": "2U/64G/2*1T SSD",
      "num": 4,
      "price": 30000,
      "total": 120000,
      "remark": ""
    },
    {
      "id": 0,
      "name": "万兆交换机",
      "spec": "24口",
      "num": 1,
      "price": 15000,
      "total": 15000,
      "remark": "新增明细"
    }
  ]
}
 */
export const edit = (data) => {
    return axios.post_raw('/purchase_contract/edit', data)
}
// edit-编辑接口后台输出数据：
/**
{
    "code": 200,
    "data": 200,
    "msg": "Success"
}
*/

// destroy-批量删除接口输入参数：
/**
{
  "ids": "3,4"
}
 */
export const destroy = (ids) => {
    return axios.post('/purchase_contract/destroy', { ids: ids })
}
// destroy-批量删除接口后台输出数据：
/**
{
    "code": 200,  // 只有200表示操作成功
    "data": "",
    "msg": "Success"
}
 */

```