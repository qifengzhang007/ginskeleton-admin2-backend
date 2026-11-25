# Checklist

## 命令参数
- [ ] `gen-api -h` 显示帮助
- [ ] `gen-api` 不传参数时终止并提示用法，退出码非 0，`docs-api/` 无变化
- [ ] `gen-api leave_request,purchase_contract` 只重写这两个路由组文档，README 与 manifest 合并更新，其他路由组文档不变
- [ ] `gen-api all` / `ALL` / `All` 全量生成
- [ ] 不存在的路由组：终止并提示不存在的名称与全部可用路由组

## 静态提取
- [ ] 全量生成时路由条数与 `routers/web.go` 中实际定义的条数一致
- [ ] 嵌套分组路由的完整路径正确（如 `/admin/purchase_contract/children_list`）
- [ ] 带验证器的路由均输出入参：字段名称、类型、是否必填、示例值、字段含义解释（取字段行尾注释，无注释时为空）
- [ ] 入参示例值为按 binding 规则生成的最小合法值
- [ ] 嵌套结构（如 `children` 数组）正确展开
- [ ] 提交格式判定正确：`ShouldBindJSON` → JSON，`ShouldBind` → 表单/query
- [ ] 每个接口条目显示相关数据表（调用链涉及的 `tb_` 表）

## 真实采样
- [ ] 仅 GET 接口发起 HTTP 请求；新增/编辑/删除类接口零请求、零数据写入
- [ ] `purchase_contract` 的 `list`、`children_list` 出参为真实响应，列表保留前 3 条并有标注
- [ ] `leave_request` 路由组的 GET 接口出参为真实响应或标注未采样原因
- [ ] `create`、`edit`、`destroy` 入参完整（含子表结构），出参为统一模板并标注未真实执行
- [ ] 采样失败（权限、缺参数、服务未启动）只标注原因，不中断

## 出参字段含义
- [ ] 内置通用字段（code、msg、data、count 等）有注释
- [ ] `field-notes.yml` 中已有的补充出现在对应字段后
- [ ] 其余字段标注 `// （待补充）`，并出现在 README 与 manifest 的待补充清单中（接口、字段、相关数据表）
- [ ] 命令执行过程中不为出参含义连接数据库
- [ ] 重新生成后 `field-notes.yml` 不被修改，补充的含义出现在文档中，待补充清单相应减少

## 接口文档
- [ ] 每个接口条目含：锚点、接口名称、请求方式与路由地址、鉴权、提交格式、相关数据表、入参表、入参示例、带 `//` 注释的出参示例、出参来源
- [ ] README 第一章为接口授权说明：验证码获取、登录获取 token、请求头格式、token 有效期、刷新 token、接口权限校验、统一响应格式与错误码，数值与 `config/config.yml` 一致
- [ ] README 每个路由组一章，章节内列出该组全部接口，链接指向 `<路由组>.md` 对应条目的锚点且可跳转
- [ ] `docs-api/manifest.json` 含项目信息、MCP 名称、路由组清单与文件名、各路由组接口数与生成时间、采样情况、待补充字段清单
- [ ] 全量生成会清理已登记但已不存在的旧分组文档；重复生成不删除 `docs-api/` 下其他文件

## Trae 对接参数
- [ ] `docs-api/trae-mcp.json` 为合法 JSON，键为 `mcpServers`
- [ ] server 名称为 `Mcp.Name` + `-mcp-api`（如 `gin-skeleton-admin2-mcp-api`）
- [ ] `command` 为 MCP 可执行文件绝对路径；`args` 含 `--docs-dir`、`docs-api` 绝对路径、`--go`、go 可执行文件绝对路径；反斜杠已转义
- [ ] 命令执行后控制台打印对接参数内容
- [ ] MCP 可执行文件不存在时仍输出对接参数，并提示编译命令

## MCP 名称
- [ ] `Mcp.Name` 为 `gin-skeleton-admin2` 时，对外名称为 `gin-skeleton-admin2-mcp-api`，出现在 README、manifest 与 `trae-mcp.json` 中
- [ ] `Mcp.Name` 留空时使用 `Project.Key` + `-mcp-api`

## MCP（docs-api-mcp）
- [ ] `docs-api-mcp/` 有独立的 go.mod，MCP 不 import 后端项目的任何包，MCP 进程启动不触发数据库连接与定时任务
- [ ] 已编译出 `docs-api-mcp/docs-api-mcp.exe`
- [ ] 按 `trae-mcp.json` 的 `command` 与 `args` 可启动 MCP

### 查询方向
- [ ] `list_groups` 返回 project_key、MCP 名称、数据生成时间、路由组名称、中文说明、接口数量
- [ ] `query_api(groups="purchase_contract")` 返回该路由组文档内容（含字段含义注释）
- [ ] `query_api(groups="leave_request,purchase_contract")` 按路由组分段返回
- [ ] 路由组不存在时返回不存在的名称与全部可用路由组，不猜测，并提示可调用 `gen_api`
- [ ] `routers/web.go` 更新时，查询返回头部提示调用 `gen_api` 重新生成

### 生成方向
- [ ] `gen_api(groups="purchase_contract")` 触发文档生成，返回执行状态、生成结果摘要（路由组、接口数、采样情况、文档路径）、待补充字段清单
- [ ] 存在待补充字段时，返回「通过 mcp dbx 提取字段注释核心含义、写入 `field-notes.yml` 后再次调用 gen_api」的下一步指令
- [ ] 不存在待补充字段时，返回「接口文档已完整，前端可通过 query_api 查询」
- [ ] `gen-api` 失败时返回失败状态与命令输出末尾部分
- [ ] `gen_api(groups="all")` 全量生成，返回各路由组的待补充字段数量
- [ ] `groups` 含不合法字符时被拒绝，不执行命令
- [ ] 子进程超过 5 分钟时被终止并返回失败
- [ ] `gen_api` 执行期间 MCP 进程本身不触发 bootstrap 初始化（仅子进程执行）

## 技能文档
- [ ] 后端两份 SKILL.md 的 4.3 已改为简洁 js-api 格式，并写明由 AI 调用 `gen_api`、通过 mcp dbx 补充出参含义、再次调用 `gen_api` 的流程，以及首次使用的人工操作
- [ ] 前端两份 SKILL.md 的 1.2 已改为通过 MCP 查询接口信息

## 约束
- [ ] 未修改 bootstrap、factory、controller、model、middleware、validator、routers 下的任何代码
- [ ] `command/cmd/root.go` 仅新增一行命令注册
- [ ] 任务过程中产生的临时文件已清理
