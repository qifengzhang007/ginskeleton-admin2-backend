# 接口文档自动生成（gen-api）+ 接口查询 MCP（docs-api-mcp）Spec  

**新功能需求开发**  
本项目需要增加api接口文档生成功能，并且通过mcp提供接口文档查询能力，这样前端开发软件，例如 TRAE配置连接mcp后，就可以通过前端接口文件中的关键词，直接查询后端接口最新入参、出参完整格式，在Ai时代，作为全栈开发、垂直开发者，可以全面提升开发效率。 

MCP 直接面向 Trae 提供「生成」与「查询」两个方向的能力，新开发一套 `gen_api` 工具，当用户通过 `trae` 开发时，直接通过自然语言描述出关键词“生成XXXX模块接口文档”，那么 trae 就可以调用mcp，再由mcp调用 gen-api 生成接口文档，个别接口字段需要补充时，继续由trae 调用 dbx 补充，完善接口文档。

当用户使用 trae 开发前端项目时，前端接口文件位置一般在 `src/api/` 目录下，具体的接口文档中会注明: “ 请通过 `xxx-mcp` 查询接口获取最新文档”，关键词 `users,leave_request` ” ,这样trae在开发前端时，需要获取接口详就可以自动查询mcp获取最新接口。

总之: 本次开发的mcp、gen-api核心出发点，都是为了完善本项目使用 trae 开发时的生态，这样开发者全程就可以通过自然语言指挥trae，最终由trae调用各种工具，完成后端到前端的垂直开发。

## Why

后端接口开发完毕后，前端需要的接口定义目前靠人工阅读代码、手写 js 再复制到前端，衔接效率极低；apifox 等中间环节同样费事。目标是：后端接口文档由 AI 触发生成、出参含义由 AI 结合 dbx 补充、前端 AI 通过 MCP 按路由组查询，全程由 Trae + AI 完成。

## 可行性结论

方案可行，依据：

- `gen-api` 是独立的 cli 命令，MCP 可以在子进程中执行它并把结果返回给 AI；MCP 进程本身仍不 import 后端项目的任何包，不触发 bootstrap 初始化。
- 生成完毕后的「请通过 mcp dbx 补充待补充字段」可以作为工具返回内容的一部分，AI 在同一会话中接着调用 dbx，不需要人转述。
- 仍需人工做的只有两件一次性操作：编译一次 MCP、把 `trae-mcp.json` 添加到 Trae 的 MCP 配置。

## 职责划分

| 组件 | 目录 | 职责 |
| --- | --- | --- |
| `gen-api` 命令 | `command/cmd/gen_api/` | 生成后端项目的接口文档（底层执行者，仍可手动运行） |
| 接口文档 | `docs-api/` | 给前端的接口文档，传统后端接口文档格式，供人工追踪确认细节 |
| 出参含义补充 | `docs-api/field-notes.yml` | AI 补充的出参字段含义，重新生成不丢失 |
| MCP | `docs-api-mcp/` | 面向 Trae 的入口：生成接口文档、查询接口文档 |
| 配置 | `config/docs_api.yml` | 项目标识、MCP 名称、采样账号、覆盖入参 |

## 整体流程顺序

```
【后端工作区】Trae + AI
1. AI 按技能文档开发或修改接口
2. AI 调用 MCP 工具 gen_api(groups="purchase_contract")
      └─ MCP 在后端根目录执行 gen-api purchase_contract，生成文档
      └─ 返回：生成结果摘要 + 待补充字段清单 + 下一步指令
3. 若存在待补充字段：AI 按下一步指令通过 mcp dbx 连接本地开发 mysql，
   结合接口的相关数据表提取字段注释的核心含义，写入 docs-api/field-notes.yml
4. AI 再次调用 gen_api(groups="purchase_contract")
      └─ 返回：待补充字段 0 个，该路由组文档已完整

【前端工作区】Trae + AI
5. AI 调用 list_groups（不确定路由组名称时）/ query_api(groups="users,purchase_contract")
6. AI 按返回的接口文档生成 src/api/<模块>.js，继续开发页面

【人工一次性操作】
首次使用：编译 MCP → 手动执行一次 gen-api 得到 docs-api/trae-mcp.json → 添加到 Trae 的 MCP 配置
```

## What Changes

- 新增 cli 子命令 `gen-api`，在 `command/cmd/root.go` 注册一行。
- 新增 `config/docs_api.yml`。
- 新增 `docs-api/`：README.md、`manifest.json`、每个路由组一个 `<路由组>.md`、`trae-mcp.json`；`field-notes.yml` 由 AI 维护。
- 新增 `docs-api-mcp/`：独立 Go 模块，提供 `gen_api`、`list_groups`、`query_api` 三个工具。
- 修改后端两份 SKILL.md 的「4.3」小节；修改前端两份 SKILL.md 的「1.2」小节。
- **不修改**任何骨架底层通用代码：bootstrap、factory、controller、model、middleware、validator、routers 均不动。

## 一、配置文件 `config/docs_api.yml`

```yaml
# gen-api 接口文档生成配置
Project:
  Key: ""                          # 项目唯一标识，留空则取后端项目根目录名
  Description: ""                  # 项目简要描述，可留空
Mcp:
  Name: "gin-skeleton-admin2"      # 对外 MCP 名称 = 该值 + "-mcp-api"，留空则取 Project.Key
Sample:
  IsOpen: 1                         # 是否对 GET 接口真实采样
  UserName: "admin"
  Password: ""
  ListKeepRows: 3                   # 列表出参保留的条数
Params:                             # 按接口路径覆盖采样入参
  /admin/purchase_contract/children_list:
    fk_purchase_contract_id: 1
```

- 命令自行读取该文件，不修改 bootstrap。
- 不使用 go.mod 的 module 名作为项目标识，因为所有骨架项目的 module 名都是 `ginskeleton`。

## 二、gen-api 命令（底层执行者）

### 命令参数

| 用法 | 行为 |
| --- | --- |
| `gen-api -h` | 显示帮助 |
| `gen-api`（不传参数） | 终止生成，提示用法，退出码非 0 |
| `gen-api leave_request` | 只生成该路由组 |
| `gen-api leave_request,purchase_contract` | 生成多个路由组（逗号拼接） |
| `gen-api all`（`all` / `ALL` / `All` 均可） | 生成全部路由组 |
| `gen-api 不存在的路由组` | 终止，提示不存在的名称并列出全部可用路由组 |

- 定向生成：只重写指定路由组的 `<路由组>.md`，README 与 manifest 做合并更新，其他路由组的文档不动。
- 全量生成：清理「manifest 中已登记、但当前路由中已不存在」的旧分组文档；不删除 `docs-api/` 下其他文件。

### 阶段 1 静态提取（不依赖服务）

- go/ast 解析 `routers/web.go`：追踪 Group 变量链得到完整路径（如 `/admin/users/list`），记录 `Use` 的中间件（判定是否需要 token、是否记录审计日志）。
- 每条路由提取：HTTP 方法、完整路径、路由组名称、验证器 key、分组上方的中文注释、路由上方的中文注释。
- 入参：通过验证器注册表定位结构体类型，反射读取字段（递归展开嵌入结构体）的 form/json/binding 标签；字段说明取结构体字段行尾的中文注释。
- 提交格式：`CheckParams` 调用 `ShouldBindJSON` 为 JSON；调用 `ShouldBind` 为表单（GET 为 query）。
- 入参示例值：按 binding 规则生成最小合法值。
- 相关数据表：沿「验证器 → 控制器 → model/service」的 import 关系定位接口调用链涉及的 model 包，提取这些包的 SQL 语句中出现的 `tb_` 开头的表名。

### 阶段 2 真实采样（依赖 web 服务）

- 仅对 GET 接口发起 HTTP 请求到运行中的 web 服务；新增/编辑/删除类接口不执行，出参为统一模板。
- 入参按 binding 规则自动构造最小合法值，叠加 `Params` 中的覆盖入参。
- 列表数据（`data.data` 数组）只保留前 `ListKeepRows` 条并标注。
- 采样失败（权限、参数、服务未启动、超时）只标注原因，不中断。

### 阶段 3 出参字段含义

命令不连接数据库，只负责标注与汇总：

1. 内置通用字段（`code`、`msg`、`data`、`count`、`id`、`created_at`、`updated_at`、`remark` 等）由命令直接加注释。
2. `docs-api/field-notes.yml` 中已有的补充直接带入。
3. 其余字段标注 `// （待补充）`，并汇总为待补充清单（接口、字段、相关数据表），写入 README 末尾与 manifest，供 MCP 返回给 AI。
4. 字段含义的提取由 AI 通过 mcp dbx 完成（见整体流程第 3 步），结果写入 `field-notes.yml`，再次生成时合并进文档；`field-notes.yml` 不会被命令修改。

`field-notes.yml` 示例：

```yaml
/admin/purchase_contract/list:
  fk_users_id_draft_name: 制单人账号
  detail_counts: 合同明细条数
```

### 阶段 4 写入文档

| 文件 | 内容 | 用途 |
| --- | --- | --- |
| `README.md` | 总组织文件，结构见下 | 总入口，人工浏览 |
| `<路由组>.md` | 该路由组下全部接口 | 给前端的接口文档 |
| `manifest.json` | 项目信息、MCP 名称、路由组清单与文件名、各路由组接口数与生成时间、待补充字段清单 | MCP 的索引与数据来源 |
| `trae-mcp.json` | Trae 可用的 MCP 对接参数 | 首次使用时人工添加到 Trae |
| `field-notes.yml` | AI 补充的出参字段含义 | 不被命令覆盖 |

### README.md 结构

```markdown
# gin-skeleton-admin2-backend 接口文档
项目名称、简要描述、MCP 名称、生成时间

## 一、接口授权说明            ← 固定为第一章
### 1.1 获取验证码            GET /captcha/            返回验证码 id 与图片地址
### 1.2 登录获取 token        POST /admin/users/login  表单：captcha_id、captcha_value、user_name、pass
### 1.3 请求携带 token        Header  Authorization: Bearer <token>，有效期 28800 秒
### 1.4 刷新 token            POST /admin/users/refreshtoken，过期后 86400 秒内可用旧 token 换新 token
### 1.5 接口权限              按用户所属组织机构节点 + 接口路径 + 请求方式校验，无权限返回 HTTP 405
### 1.6 统一响应格式与错误码   {code, msg, data}；200 成功、401 token 失效、405 无接口权限、400 参数校验失败

## 二、users 用户管理          ← 每个路由组一章
| 接口 | 方法 | 路径 | 说明 | 详情 |
| 用户列表 | GET | /admin/users/list |  | [查看](users.md#get-admin-users-list) |

## 三、organization 组织机构
...

## 出参含义待补充清单
| 接口 | 字段 | 相关数据表 |
```

- 第一章由命令渲染，数值取自 `config/config.yml`（token 有效期、可刷新时长、验证码键名等），登录与刷新接口的路径取自路由提取结果。
- 路由组章节的标题为「路由组名称 + 分组注释」，章节内列出该组全部接口，每个接口链接到 `<路由组>.md` 中对应条目的锚点。
- 路由组文件中的每个接口条目带显式锚点，保证 README 的链接稳定。

### 接口文档格式（每个路由组一个文件）

```markdown
# purchase_contract 采购合同

<a id="get-admin-purchase_contract-list"></a>
### 接口名称：查询
GET  /admin/purchase_contract/list
鉴权：需要 token        提交格式：query
相关数据表：tb_purchase_contract、tb_purchase_contract_detail、tb_users

入参：

| 字段名称 | 类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- |
| title | string | 否 | "" | 合同标题 |
| type | int | 是 | 1 | 合同类型 |

入参示例：
{ "title": "", "type": 1, "page": 1, "limit": 20 }

出参：
​```json
{
  "code": 200,          // 业务状态码
  "msg": "Success",     // 提示信息
  "data": {
    "count": 12,        // 总条数
    "data": [           // 列表数据（仅展示前3条）
      {
        "title": "2026年度服务器采购合同",          // （待补充）
        "fk_users_id_draft_name": "admin",         // 制单人账号
        "detail_counts": 4                         // 合同明细条数
      }
    ]
  }
}
​```
出参来源：真实采样（2026-11-25 10:20:11）
```

- 出参示例不要求是纯 JSON 文本，字段解释直接用 `//` 注释。
- 尚未补充含义的字段标注 `// （待补充）`。
- 出参来源标注三种之一：真实采样 / 统一模板（写操作接口，未真实执行）/ 未采样（原因）。

## 三、MCP：`docs-api-mcp/`

### 存放与运行

- 位于后端项目根目录 `docs-api-mcp/`，是独立的 Go 模块（目录内有自己的 go.mod），编译为一个可执行文件，stdio 传输。
- 不 import 后端项目的任何包，因此 MCP 自身的启动不触发 bootstrap 的数据库连接、定时任务等初始化。
- `gen_api` 工具通过子进程执行 `gen-api`，bootstrap 的初始化只发生在该子进程中，执行完即退出。
- SDK 使用官方 `github.com/modelcontextprotocol/go-sdk`，实现时通过 context7 核对版本与用法。

### 对外名称

- 由 `config/docs_api.yml` 的 `Mcp.Name` 决定，对外名称固定为 `Mcp.Name` + `-mcp-api`，例如 `gin-skeleton-admin2-mcp-api`。
- 多个后端项目同时开启 MCP 时，靠各自配置的不同名称区分；每个项目的文档只由自己的 MCP 读取。

### Trae 对接参数

- `gen-api` 每次执行都生成 `docs-api/trae-mcp.json`，并在控制台同时打印其内容。
- 格式与 dbx 的对接方式一致：

```json
{
  "mcpServers": {
    "gin-skeleton-admin2-mcp-api": {
      "command": "<后端根目录绝对路径>\\docs-api-mcp\\docs-api-mcp.exe",
      "args": ["--docs-dir", "<后端根目录绝对路径>\\docs-api", "--go", "<go.exe 绝对路径>"]
    }
  }
}
```

- 路径为命令运行时的后端项目根目录绝对路径；`--go` 为命令探测到的 go 可执行文件绝对路径。
- 显式传入 go 的绝对路径，是因为 Trae 启动 MCP 进程时的环境变量里不一定有 PATH，可能导致找不到 `go`。
- 首次使用的人工操作：
  1. 在 `docs-api-mcp/` 目录内执行 `go build -o docs-api-mcp.exe .`。
  2. 手动执行一次 `go run cmd/cli/main.go gen-api <路由组或 all>`，得到 `docs-api/trae-mcp.json`。
  3. 把 JSON 内容添加到后端与前端两个工作区的 Trae MCP 配置。
- 之后后端项目目录位置变化时，重新执行一次 `gen-api` 并更新配置。

### 工具 1：gen_api（生成方向）

- 入参：`groups`（必填，路由组名称，多个用逗号拼接，或 `all`）。
- 行为：在后端项目根目录下以子进程执行 `gen-api <groups>`，超时 5 分钟，超时则终止子进程并返回失败。
- 参数校验：只允许字母、数字、下划线、中划线、逗号与空白，不合法直接拒绝，不执行命令。
- 返回内容：
  1. 执行状态：成功或失败；失败时返回命令输出末尾部分（如编译错误、路由组不存在及可用路由组列表）。
  2. 生成结果摘要：各路由组的名称、接口数、采样情况（真实采样数、未采样数及原因分类）、文档路径。
  3. 待补充字段清单：接口路径、字段名、相关数据表（来自 manifest）。
  4. 下一步指令，二选一：
     - 存在待补充字段：「请通过 mcp dbx 连接本地开发 mysql（数据库名以 config/gorm_v2.yml 为准），结合各接口的相关数据表，从数据库表提取字段注释的核心含义；枚举字段列出枚举值；结果写入 docs-api/field-notes.yml 后再次调用 gen_api 重新生成。只读取数据库，不修改任何数据与后端业务代码。」
     - 不存在待补充字段：「该路由组接口文档已完整，前端可通过 query_api 查询。」
- 该工具会写入 `docs-api/` 并可能签发采样 token，属于写操作，由 Trae 的权限模式向用户确认。

### 工具 2：list_groups（查询方向）

- 入参：无。
- 返回：project_key、MCP 名称、数据生成时间、全部路由组的名称、中文说明、接口数量。

### 工具 3：query_api（查询方向）

- 入参：`groups`（必填，路由组名称，多个用逗号拼接，如 `users,purchase_contract`）。
- 返回：对应路由组文档的内容（原样返回 `<路由组>.md`），多个路由组按组分段。
- `groups` 中的名称不存在时，返回不存在的名称、全部可用路由组，并提示可调用 `gen_api` 生成。
- 头部携带 project_key 与数据生成时间。

### 数据过期提醒

- MCP 比较 `routers/web.go` 的最后修改时间与各路由组文档的最后生成时间；源码更新时，在 `list_groups` 与 `query_api` 的返回头部提示「接口文档可能过期，请调用 gen_api 重新生成」。

## 四、前端 api 文件格式（取代原 4.3 的 js 模板）

只保留函数，接口详情通过 MCP 查询：

```js-api
import axios from '@/libs/api_request'

// 请查询 ginskeleton-admin2-mcp-api 获取 leave_request 的所有接口入参、出参、注释

export const list = (params) => {
    return axios.get('/leave_request/list', params)
}
export const create = (data) => {
    return axios.post('/leave_request/create', data)
}

export const edit = (data) => {
    return axios.post('/leave_request/edit', data)
}

export const destroy = (ids) => {
    return axios.post('/leave_request/destroy', { ids: ids })
}
```

函数内调用方式由后端按提交格式决定：

| 接口提交格式 | 前端调用 |
| --- | --- |
| GET（query） | `axios.get(url, params)` |
| POST + 表单（单表业务） | `axios.post(url, data)` |
| POST + JSON（主表+子表业务） | `axios.post_raw(url, data)` |

## ADDED Requirements

### Requirement: 命令参数
`gen-api` SHALL 按参数决定生成范围。

#### Scenario: 不传参数
- **WHEN** 执行 `gen-api` 不带参数
- **THEN** 终止生成并提示用法，退出码非 0，`docs-api/` 无任何变化

#### Scenario: 定向生成
- **WHEN** 执行 `gen-api leave_request,purchase_contract`
- **THEN** 只重写这两个路由组的文档，README 与 manifest 合并更新，其他路由组文档不变

#### Scenario: 全量生成
- **WHEN** 执行 `gen-api all`
- **THEN** 生成全部路由组，并清理已登记但当前已不存在的旧分组文档

#### Scenario: 路由组不存在
- **WHEN** 指定的路由组不存在
- **THEN** 终止，提示不存在的名称与全部可用路由组

### Requirement: 路由与入参静态提取
系统 SHALL 通过 go/ast 解析 `routers/web.go`，输出全部路由及入参定义。

#### Scenario: 提取嵌套分组路由
- **WHEN** 路由为 `users.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"UserList"))`
- **THEN** 方法=GET、路径=`/admin/users/list`、路由组=`users`、key=`UserList`、需token=true、审计日志=false

#### Scenario: 非验证器路由
- **WHEN** 路由直接调用控制器
- **THEN** 仍然出现在文档中，入参标注「无参数验证器」

#### Scenario: 路由数量核对
- **WHEN** 全量生成完成
- **THEN** 路由条数与 `routers/web.go` 中实际定义的条数一致

#### Scenario: 提取字段
- **WHEN** 验证器字段为 `Type int \`form:"type" json:"type" binding:"required"\``
- **THEN** 字段名 `type`、类型 `int`、必填=是、示例值为最小合法值、说明取行尾注释

#### Scenario: 嵌套结构
- **WHEN** 字段为 `Children []PurchaseContractDetail \`json:"children" binding:"dive"\``
- **THEN** 入参以嵌套对象数组呈现，子字段同样展开

#### Scenario: 提交格式判定
- **WHEN** `CheckParams` 调用 `ShouldBindJSON` / `ShouldBind`
- **THEN** 判定为 JSON / 表单（GET 为 query）

#### Scenario: 相关数据表
- **WHEN** 生成接口条目
- **THEN** 显示该接口调用链涉及的 `tb_` 数据表

### Requirement: 真实响应采样
系统 SHALL 仅对 GET 接口发起真实 HTTP 请求，写操作接口不执行。

#### Scenario: GET 接口采样成功
- **WHEN** web 服务运行中、采样账号有权限、入参可构造
- **THEN** 出参为真实响应；`data.data` 只保留前 3 条并标注

#### Scenario: 写操作接口
- **WHEN** 接口为新增/编辑/删除类
- **THEN** 不发起请求，出参为统一模板 `{"code":200,"data":"","msg":"Success"}` 并标注未真实执行

#### Scenario: 采样失败不中断
- **WHEN** 某接口采样失败
- **THEN** 出参标注原因，继续处理其余接口，完整生成文档

### Requirement: 出参字段含义
系统 SHALL 为出参字段标注含义，并汇总待补充清单。

#### Scenario: 通用字段与已补充字段
- **WHEN** 出参字段属于内置通用字段，或已在 `field-notes.yml` 中有补充
- **THEN** 字段后附上对应含义

#### Scenario: 待补充字段
- **WHEN** 出参字段既不是通用字段，也没有补充
- **THEN** 标注 `// （待补充）`，并进入 README 与 manifest 的待补充清单（接口、字段、相关数据表）

#### Scenario: 补充不丢失
- **WHEN** `field-notes.yml` 写入后重新生成该路由组
- **THEN** 补充的含义出现在文档中，待补充清单相应减少；`field-notes.yml` 不被修改

#### Scenario: 命令不连库
- **WHEN** 执行 `gen-api`
- **THEN** 命令不为出参含义连接数据库，字段含义由 AI 通过 mcp dbx 提取

### Requirement: 接口文档
`gen-api` SHALL 按传统后端接口文档格式生成文档。

#### Scenario: 接口条目格式
- **WHEN** 查看任一接口条目
- **THEN** 包含：锚点、接口名称、请求方式与路由地址、鉴权、提交格式、相关数据表、入参表（字段名称、类型、是否必填、示例值、字段含义解释）、入参示例、带 `//` 注释的出参示例、出参来源

#### Scenario: README 第一章：接口授权说明
- **WHEN** 生成完成
- **THEN** README 第一章为接口授权说明，含验证码获取、登录获取 token、请求头格式、token 有效期、刷新 token、接口权限校验、统一响应格式与错误码；数值取自 `config/config.yml` 与路由提取结果

#### Scenario: README 路由组章节
- **WHEN** 查看 README 第一章之后的内容
- **THEN** 每个路由组一章，章节内列出该组全部接口，每个接口链接到 `<路由组>.md` 中对应条目的锚点

#### Scenario: 示范路由组验收
- **WHEN** 生成 `leave_request`、`purchase_contract`
- **THEN** 两个路由组文档完整；`purchase_contract` 的 `list`、`children_list` 为真实响应，`create`、`edit`、`destroy` 入参完整（含 `children` 子表结构）、出参为统一模板

### Requirement: MCP 生成接口文档
MCP SHALL 提供 `gen_api` 工具，由 AI 触发文档生成。

#### Scenario: 生成成功且存在待补充字段
- **WHEN** 调用 `gen_api(groups="purchase_contract")` 且有待补充字段
- **THEN** 返回执行状态、生成结果摘要、待补充字段清单，以及「通过 mcp dbx 提取字段注释核心含义后写入 `field-notes.yml` 并再次调用 gen_api」的下一步指令

#### Scenario: 生成成功且无待补充字段
- **WHEN** 调用 `gen_api` 后该路由组无待补充字段
- **THEN** 返回「接口文档已完整，前端可通过 query_api 查询」

#### Scenario: 命令执行失败
- **WHEN** `gen-api` 返回非 0（编译错误、路由组不存在等）
- **THEN** 返回失败状态与命令输出末尾部分

#### Scenario: 全量生成
- **WHEN** 调用 `gen_api(groups="all")`
- **THEN** 生成全部路由组，返回内容包含各路由组的待补充字段数量

#### Scenario: 参数不合法
- **WHEN** `groups` 含字母、数字、下划线、中划线、逗号、空白以外的字符
- **THEN** 拒绝执行并说明原因

#### Scenario: 执行超时
- **WHEN** 子进程超过 5 分钟未结束
- **THEN** 终止子进程并返回失败

### Requirement: Trae 对接参数
`gen-api` SHALL 输出 Trae 可用的 MCP 对接参数。

#### Scenario: 生成对接参数
- **WHEN** 执行 `gen-api`
- **THEN** 生成 `docs-api/trae-mcp.json` 并在控制台打印，键为 `mcpServers`，server 名称为 `Mcp.Name` + `-mcp-api`，`command` 为 MCP 可执行文件绝对路径，`args` 含 `--docs-dir`、`docs-api` 绝对路径、`--go`、go 可执行文件绝对路径

#### Scenario: 未编译
- **WHEN** MCP 可执行文件不存在
- **THEN** 仍然输出对接参数，并在控制台提示在 `docs-api-mcp/` 目录内执行 `go build -o docs-api-mcp.exe .`

### Requirement: MCP 查询接口文档
MCP SHALL 提供 `list_groups` 与 `query_api`，只读取 `docs-api/` 下的文档。

#### Scenario: list_groups
- **WHEN** 调用 `list_groups`
- **THEN** 返回 project_key、MCP 名称、数据生成时间、全部路由组的名称、中文说明、接口数量

#### Scenario: 查询单个路由组
- **WHEN** 调用 `query_api(groups="purchase_contract")`
- **THEN** 返回该路由组文档内容（含字段含义注释）

#### Scenario: 查询多个路由组
- **WHEN** 调用 `query_api(groups="leave_request,purchase_contract")`
- **THEN** 按路由组分段返回两组全部接口

#### Scenario: 路由组不存在
- **WHEN** `groups` 中含不存在的名称
- **THEN** 返回不存在的名称与全部可用路由组，不猜测，并提示可调用 `gen_api` 生成

#### Scenario: 数据过期提醒
- **WHEN** `routers/web.go` 的修改时间晚于路由组文档的生成时间
- **THEN** 返回头部提示调用 `gen_api` 重新生成

### Requirement: MCP 名称可配置
MCP 对外名称 SHALL 由 `config/docs_api.yml` 的 `Mcp.Name` 决定，并写入文档。

#### Scenario: 自定义名称
- **WHEN** `Mcp.Name` 为 `gin-skeleton-admin2`
- **THEN** 对外名称为 `gin-skeleton-admin2-mcp-api`，出现在 README、manifest 与 `trae-mcp.json` 中

#### Scenario: 留空
- **WHEN** `Mcp.Name` 留空
- **THEN** 使用 `Project.Key` + `-mcp-api`

### Requirement: 技能文档联动
#### Scenario: 后端开发完毕
- **WHEN** 后端 AI 按技能文档开发或修改了接口
- **THEN** 技能文档要求：调用 `gen_api(<路由组>)`；若返回有待补充字段，则通过 mcp dbx 提取字段注释的核心含义写入 `field-notes.yml`，再次调用 `gen_api` 直到待补充为 0；最后输出该路由组的简洁 js-api 片段

#### Scenario: 前端开发页面
- **WHEN** 前端 AI 开始开发页面
- **THEN** 通过 `list_groups` / `query_api` 获取接口信息，按简洁格式生成 `src/api/<模块>.js`；路由组不存在时，提示用户先在后端开发接口并由后端 AI 调用 `gen_api`

## MODIFIED Requirements

### Requirement: 后端 SKILL.md「4.3 输出前端请求接口时所需要的js文件接口内容」
原为包含入参、出参注释块的 js 模板；修改为本文档「四、前端 api 文件格式」的简洁格式，并说明开发完毕后由 AI 调用 `gen_api` 及补充出参含义的流程。

### Requirement: 前端 SKILL.md「1.2」
原为「用户没有提供接口格式则弹出对话框提示输入」；修改为：先通过 MCP `list_groups` / `query_api` 获取接口信息。

## REMOVED Requirements

### Requirement: 提示词文件 field-notes-prompt.md
**Reason**：AI 直接从 `gen_api` 的返回中获取下一步指令，不再需要人工复制提示词转发。
**Migration**：下一步指令内嵌在 `gen_api` 的返回内容中。

### Requirement: 人工执行 gen-api 作为常规流程
**Reason**：按评审意见改为由 AI 调用 `gen_api`。
**Migration**：命令行方式保留，仅用于首次引导与排查问题。

## 生成接口文档时，需要注意以下事项：
1. **采样 token 的来源**：登录接口挂有图形验证码中间件（进程内生成，无法程序化识别），命令在子进程内直接复用现有登录函数链签发 token。
token 有效期为8小时，执行任务前请记录在 `config/docs_api.yml` 中的 `token` 字段中，同时记录最近生成的时间点，档超过7小时以后，再通过项目已有函数重新获取token，不要每次执行任务都生成一个token。
2. **采样账号必须有接口的 casbin 权限**， 在 `config/docs_api.yml` 中配置账号生成api接口文档时使用的账号，默认为 `admin` ，密码为 `admin9527` .  
3. **必填参数没有可用值时无法采样**，由 `Params` 覆盖入参提供。
4. **web 服务未启动**时不中断，GET 出参标注未采样。
5. **只对 GET 采样**，审计中间件只挂在 POST 路由上，不会写入审计噪音。
6. **`gen-api` 的子进程会执行 bootstrap 初始化**（既有 cli 行为，含工作流定时任务协程），执行完即退出；MCP 进程本身不执行。
7. **`gen_api` 调用耗时**：通过 `go run` 执行，首次需要编译，约 10 秒；之后有编译缓存，速度很快。已确认可接受。
8. **文档不是实时的**：接口有改动后需要 AI 再次调用 `gen_api`，查询工具只做过期提醒。
9. **采样账号密码明文**存放在 `config/docs_api.yml`，与现有 `gorm_v2.yml` 管理方式一致。已确认：该文件直接提交到仓库，不加入 `.gitignore`（开发环境，数据均为 demo 或非敏感数据）。
10. **出参业务字段的含义需要一轮 dbx 补充**：首次生成后必有一次待补充，补充并重新生成后才完整。
11. **写操作接口未真实执行**，其出参只有统一模板，没有业务字段需要补充。
12. **`gen_api` 是写操作工具**：会写入 `docs-api/`，是否每次需要用户确认取决于 Trae 的权限模式。

## 非目标（本次不做）

- 自动写入前端 `src/api/`。
- `routers/api.go` 门户路由。
- Trae 之外的客户端适配。
