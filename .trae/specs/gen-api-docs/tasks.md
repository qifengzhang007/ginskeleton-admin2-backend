# Tasks

## 第一部分：gen-api 命令（后端项目，底层执行者）

- [ ] Task 1: 验证 cli 入口可运行
  - [ ] SubTask 1.1: 在项目根目录执行 `go run cmd/cli/main.go -h`，确认 bootstrap 初始化、软链接创建在 Windows 上可用
  - [ ] SubTask 1.2: 若失败，记录错误并停止后续任务，反馈给用户

- [ ] Task 2: 配置文件与命令参数（`config/docs_api.yml` + `command/cmd/gen_api/cmd.go`）
  - [ ] SubTask 2.1: 新建 `config/docs_api.yml`：Project.Key、Project.Description、Mcp.Name、Sample、Params；命令自行读取，不修改 bootstrap
  - [ ] SubTask 2.2: 解析位置参数：不传则终止并提示用法；`all/ALL/All` 全量；逗号拼接的多个路由组定向生成；不存在则终止并列出可用路由组

- [ ] Task 3: 路由静态提取器（`command/cmd/gen_api/route_scanner.go`）
  - [ ] SubTask 3.1: go/ast 解析 `routers/web.go`：追踪 Group 变量链得到完整路径、`Use` 的中间件（判定 token/审计）
  - [ ] SubTask 3.2: 提取每条路由的方法、路径、路由组名称、验证器 key、分组注释、路由注释
  - [ ] SubTask 3.3: 自检：路由条数与 web.go 中实际条数一致

- [ ] Task 4: 入参提取器（`command/cmd/gen_api/param_extractor.go`）
  - [ ] SubTask 4.1: 解析 `web_register_validator.go`，建立 key → 验证器结构体类型
  - [ ] SubTask 4.2: 反射读取字段（递归嵌入结构体）的 form/json/binding 标签，AST 读取字段行尾中文注释
  - [ ] SubTask 4.3: 判定提交格式：`ShouldBindJSON` → json；`ShouldBind` → form/query
  - [ ] SubTask 4.4: 按 binding 规则生成最小合法的入参示例值

- [ ] Task 5: HTTP 采样器（`command/cmd/gen_api/sampler.go`）
  - [ ] SubTask 5.1: 进程内复用现有登录函数链签发 token
  - [ ] SubTask 5.2: 按入参表自动构造最小合法入参，叠加 `Params` 覆盖入参；缺必填值则跳过并记录原因
  - [ ] SubTask 5.3: 仅对 GET 发起 HTTP 请求，超时 10 秒；失败分类记录原因；列表保留前 `ListKeepRows` 条
  - [ ] SubTask 5.4: 非 GET 接口不请求，出参使用统一模板

- [ ] Task 6: 相关数据表与出参含义（`command/cmd/gen_api/field_meaning.go`）
  - [ ] SubTask 6.1: 沿验证器 → 控制器 → model/service 的 import 关系定位每个接口涉及的 model 包，提取其 SQL 中的 `tb_` 表名
  - [ ] SubTask 6.2: 出参字段含义：内置通用字段由命令加注释；`field-notes.yml` 中已有的补充带入；其余标注「待补充」；不连接数据库

- [ ] Task 7: 文档渲染（`command/cmd/gen_api/renderer.go`）
  - [ ] SubTask 7.1: 每个路由组生成 `docs-api/<路由组>.md`：锚点、接口名称、请求方式与路由地址、鉴权、提交格式、相关数据表、入参表（字段名称、类型、是否必填、示例值、字段含义解释）、入参示例、带 `//` 注释的出参示例、出参来源
  - [ ] SubTask 7.2: 生成 `docs-api/README.md`：第一章接口授权说明（数值取自 `config/config.yml` 与路由提取结果）；其后每个路由组一章并链接到详情锚点；末尾为出参含义待补充清单
  - [ ] SubTask 7.3: 生成 `docs-api/manifest.json`：项目信息、MCP 名称、路由组清单与文件名、各路由组接口数与生成时间、采样情况、待补充字段清单
  - [ ] SubTask 7.4: 生成 `docs-api/trae-mcp.json`（键 `mcpServers`，名称为 `Mcp.Name` + `-mcp-api`，`command` 为 MCP 可执行文件绝对路径，`args` 含 `--docs-dir`、`docs-api` 绝对路径、`--go`、go 可执行文件绝对路径），并在控制台打印；MCP 可执行文件不存在时提示编译命令
  - [ ] SubTask 7.5: 定向生成时只重写指定路由组文档，README 与 manifest 合并更新；全量生成时清理已登记但已不存在的旧分组文档；不覆盖 `field-notes.yml`

- [ ] Task 8: 注册命令并验证
  - [ ] SubTask 8.1: `command/cmd/root.go` 增加 `RootCmd.AddCommand(gen_api.Cmd)`（仅此一行）
  - [ ] SubTask 8.2: `go build ./...` 通过
  - [ ] SubTask 8.3: 验证不传参数终止、`gen-api leave_request,purchase_contract` 定向生成、`gen-api all` 全量生成、不存在的路由组终止
  - [ ] SubTask 8.4: 检查 `purchase_contract` 的 `list` 出参注释、README 待补充清单、manifest、`trae-mcp.json` 是否符合预期

## 第二部分：MCP（`docs-api-mcp/`，后端项目根目录下）

- [ ] Task 9: MCP 骨架与查询工具
  - [ ] SubTask 9.1: 通过 context7 核对 `github.com/modelcontextprotocol/go-sdk` 的版本与用法
  - [ ] SubTask 9.2: 建立独立 go module（目录内自带 go.mod），stdio 传输；不 import 后端项目任何包
  - [ ] SubTask 9.3: 启动参数 `--docs-dir`（指向 `docs-api/`）、`--go`（go 可执行文件绝对路径，未传则从 PATH 查找）；读取 manifest.json
  - [ ] SubTask 9.4: 实现 `list_groups`：返回 project_key、MCP 名称、数据生成时间、路由组名称、中文说明、接口数量
  - [ ] SubTask 9.5: 实现 `query_api`：接受 2 个参数——`entry`（项目入口 web/api/grpc，必填）与 `api`（具体接口路径关键词，如 `/system_menu/edit` 或 `system_menu/get_by_fid`，必填）；按关键词匹配 manifest 中的接口（优先全路径相等或以 `/关键词` 结尾的精确匹配，无精确结果时退化为包含匹配），按接口锚点从所属路由组 `<路由组>.md` 中截取单个接口的文档片段原样返回；未命中时返回不存在的关键词与全部可用接口路径（按路由组归纳）并提示可调用 `gen_api`
  - [ ] SubTask 9.6: `routers/web.go` 修改时间晚于路由组文档生成时间时，在返回头部提示调用 `gen_api` 重新生成

- [ ] Task 10: gen_api 生成工具
  - [ ] SubTask 10.1: `groups` 必填；只允许字母、数字、下划线、中划线、逗号与空白，不合法则拒绝执行
  - [ ] SubTask 10.2: 在后端项目根目录（由 `--docs-dir` 的上级目录得到）以子进程执行 `<go> run ./cmd/cli gen-api <groups>`，超时 5 分钟，超时终止子进程
  - [ ] SubTask 10.3: 返回执行状态；失败时返回命令输出末尾部分
  - [ ] SubTask 10.4: 成功时读取 manifest，返回生成结果摘要（路由组、接口数、采样情况、文档路径）与待补充字段清单
  - [ ] SubTask 10.5: 按是否存在待补充字段，返回对应的下一步指令

- [ ] Task 11: 编译 MCP 并验证
  - [ ] SubTask 11.1: 在 `docs-api-mcp/` 目录内执行 `go build -o docs-api-mcp.exe .`
  - [ ] SubTask 11.2: 按 `docs-api/trae-mcp.json` 中的 `command` 与 `args` 启动 MCP，通过 stdio 发送工具调用
  - [ ] SubTask 11.3: 验证 `list_groups` 返回正确；验证 `query_api(entry="web", api="/system_menu/edit")` 与 `query_api(entry="web", api="system_menu/get_by_fid")` 返回单个接口的入参、出参文档，不存在的接口关键词返回全部可用接口路径提示
  - [ ] SubTask 11.4: 验证 `gen_api(groups="purchase_contract")` 能触发文档生成并返回摘要、待补充清单与下一步指令；`gen_api(groups="不合法;字符")` 被拒绝

## 第三部分：技能文档

- [ ] Task 12: 更新技能文档
  - [ ] SubTask 12.1: 后端 `SKILL.md` 与 `.trae/skills/后端api新接口开发-api接口调用链追踪/SKILL.md`：4.3 改为简洁 js-api 格式；开发完毕后由 AI 调用 `gen_api(<路由组>)`，有待补充字段则通过 mcp dbx 提取字段注释的核心含义写入 `field-notes.yml` 并再次调用 `gen_api`；写明首次使用的人工操作（编译 MCP、把 `trae-mcp.json` 添加到 Trae）
  - [ ] SubTask 12.2: 前端 `gin-skeleton-admin2-frontend/SKILL.md` 与 `.trae/skills/前端页面开发-编写/SKILL.md`：1.2 改为通过 MCP 查询

# Task Dependencies

- [Task 2] depends on [Task 1]
- [Task 3] depends on [Task 2]
- [Task 4] depends on [Task 3]
- [Task 5] depends on [Task 4]
- [Task 6] depends on [Task 3], [Task 4]
- [Task 7] depends on [Task 5], [Task 6]
- [Task 8] depends on [Task 7]
- [Task 9] depends on [Task 8]
- [Task 10] depends on [Task 9]
- [Task 11] depends on [Task 10]
- [Task 12] depends on [Task 8], [Task 11]
