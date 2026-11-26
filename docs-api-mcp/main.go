// docs-api-mcp：面向 Trae 的接口文档 MCP 服务（独立 go module，不 import 后端项目任何包）
//
// 提供 3 个工具：
//   - gen_api      生成接口文档（子进程执行后端项目的 gen-api 命令，属写操作）
//   - list_groups  查询全部路由组概要
//   - query_api    按项目入口 + 接口路径关键词查询单个接口的入参、出参文档
//
// 启动参数：
//   --docs-dir  后端项目 docs-api 目录绝对路径（必填）
//   --go        go 可执行文件绝对路径（可选，未传则从 PATH 查找）
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// manifest.json 对应的本地结构（只读取关心的字段）
type manifestApi struct {
	Title  string `json:"title"`
	Method string `json:"method"`
	Path   string `json:"path"`
	Anchor string `json:"anchor"`
}

type manifestGroup struct {
	Name         string        `json:"name"`
	Comment      string        `json:"comment"`
	File         string        `json:"file"`
	ApiCount     int           `json:"api_count"`
	GeneratedAt  string        `json:"generated_at"`
	Sampled      int           `json:"sampled"`
	NotSampled   int           `json:"not_sampled"`
	PendingCount int           `json:"pending_count"`
	Apis         []manifestApi `json:"apis"`
}

type pendingField struct {
	Path  string `json:"path"`
	Field string `json:"field"`
}

type manifest struct {
	ProjectKey  string          `json:"project_key"`
	Description string          `json:"description"`
	McpName     string          `json:"mcp_name"`
	GeneratedAt string          `json:"generated_at"`
	Groups      []manifestGroup `json:"groups"`
	Pending     []pendingField  `json:"pending_fields"`
}

var (
	docsDir string
	goExe   string
)

func main() {
	flag.StringVar(&docsDir, "docs-dir", "", "后端项目 docs-api 目录绝对路径（必填）")
	flag.StringVar(&goExe, "go", "", "go 可执行文件绝对路径（可选，默认从 PATH 查找）")
	flag.Parse()

	if docsDir == "" {
		fmt.Fprintln(os.Stderr, "缺少 --docs-dir 参数（指向后端项目 docs-api 目录）")
		os.Exit(1)
	}
	if goExe == "" {
		if p, err := exec.LookPath("go"); err == nil {
			goExe = p
		} else {
			fmt.Fprintln(os.Stderr, "未找到 go 可执行文件，请通过 --go 显式指定")
			os.Exit(1)
		}
	}

	server := mcp.NewServer(&mcp.Implementation{Name: filepath.Base(docsDir) + "-mcp", Version: "v1.1.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gen_api",
		Description: "生成（或重新生成）后端接口文档。入参 entry：入口类型 web/api/grpc（可选，默认 web，不确定时先与用户确认）；groups：路由组名称，多个用英文逗号拼接，或 all 表示全部。属写操作：会更新 docs-api/<entry>/ 下的文档文件。",
	}, handleGenApi)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_groups",
		Description: "列出接口文档中的全部路由组：名称、中文说明、接口数量，以及数据生成时间。入参 entry：入口类型 web/api/grpc（可选，默认 web）。",
	}, handleListGroups)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "query_api",
		Description: "查询单个接口的入参、出参文档。入参 entry：项目入口 web/api/grpc（必填）；api：具体接口关键词，即前端请求路径，如 /system_menu/edit 或 system_menu/get_by_fid（必填）。前端接口文件中可加注释提示 AI 调用本工具查询接口详情。",
	}, handleQueryApi)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Fprintln(os.Stderr, "MCP 服务异常退出:", err.Error())
		os.Exit(1)
	}
}

// backendRoot 由 docs-dir 的上级目录得到后端项目根目录
func backendRoot() string {
	return filepath.Dir(docsDir)
}

func loadManifest(entry string) (*manifest, error) {
	data, err := os.ReadFile(filepath.Join(docsDir, entry, "manifest.json"))
	if err != nil {
		return nil, fmt.Errorf("读取 manifest.json 失败: %w（请先调用 gen_api 为该入口生成文档）", err)
	}
	m := &manifest{}
	if err := json.Unmarshal(data, m); err != nil {
		return nil, fmt.Errorf("解析 manifest.json 失败: %w", err)
	}
	return m, nil
}

// normalizeEntry 校验并归一化入口类型，默认 web
func normalizeEntry(entry string) (string, error) {
	entry = strings.ToLower(strings.TrimSpace(entry))
	if entry == "" {
		return "web", nil
	}
	if entry != "web" && entry != "api" && entry != "grpc" {
		return "", fmt.Errorf("entry 只允许 web、api、grpc（默认 web），收到: %q", entry)
	}
	return entry, nil
}

// staleHint 比较 routers/<entry>.go 修改时间与文档生成时间，过期则返回提示
func staleHint(entry string) string {
	webGo := filepath.Join(backendRoot(), "routers", entry+".go")
	info, err := os.Stat(webGo)
	if err != nil {
		return ""
	}
	m, err := loadManifest(entry)
	if err != nil || m.GeneratedAt == "" {
		return ""
	}
	genAt, err := time.ParseInLocation("2006-01-02 15:04:05", m.GeneratedAt, time.Local)
	if err != nil {
		return ""
	}
	if info.ModTime().After(genAt) {
		return "⚠ 接口文档可能过期（routers/" + entry + ".go 在文档生成之后有修改），请调用 gen_api 重新生成。"
	}
	return ""
}

// ---------- 工具 1：gen_api ----------

// entryPtr 归一化可选 entry（jsonschema 中为可选字段，缺省默认 web）
func entryPtr(p *string) (string, error) {
	if p == nil {
		return "web", nil
	}
	return normalizeEntry(*p)
}

type genApiIn struct {
	Entry  *string `json:"entry,omitempty" jsonschema:"入口类型：web/api/grpc（可选，默认 web；用户未明确时先询问）"`
	Groups string  `json:"groups" jsonschema:"路由组名称，多个用英文逗号拼接，或 all 表示全部（必填）"`
}

var groupsArgRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-,\s]+$`)

func handleGenApi(ctx context.Context, req *mcp.CallToolRequest, in genApiIn) (*mcp.CallToolResult, any, error) {
	entry, err := entryPtr(in.Entry)
	if err != nil {
		return nil, nil, err
	}
	groups := strings.TrimSpace(in.Groups)
	if groups == "" {
		return nil, nil, fmt.Errorf("groups 必填：路由组名称（多个用英文逗号拼接）或 all")
	}
	if !groupsArgRegex.MatchString(groups) {
		return nil, nil, fmt.Errorf("groups 含不合法字符，只允许字母、数字、下划线、中划线、逗号与空白")
	}

	// 子进程执行 gen-api，超时 5 分钟
	runCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	cmdArgs := []string{"run", "./cmd/cli", "gen-api", entry, groups}
	cmd := exec.CommandContext(runCtx, goExe, cmdArgs...)
	cmd.Dir = backendRoot()
	output, err := cmd.CombinedOutput()
	outText := string(output)
	if runCtx.Err() == context.DeadlineExceeded {
		return nil, nil, fmt.Errorf("gen-api 子进程执行超时（5 分钟），已终止")
	}
	if err != nil {
		tail := outText
		if len(tail) > 3000 {
			tail = tail[len(tail)-3000:]
		}
		return nil, nil, fmt.Errorf("gen-api 执行失败（%v），命令输出末尾：\n%s", err, tail)
	}

	// 读取 manifest 汇总生成结果
	var sb strings.Builder
	sb.WriteString("【执行状态】成功（入口：" + entry + "）\n\n")
	m, mErr := loadManifest(entry)
	if mErr != nil {
		sb.WriteString("生成结果摘要读取失败：" + mErr.Error() + "\n")
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: sb.String()}}}, nil, nil
	}

	// 仅汇总本次涉及的路由组
	var targets []string
	for _, g := range strings.Split(groups, ",") {
		g = strings.TrimSpace(g)
		if g == "" {
			continue
		}
		if g == "all" || g == "ALL" || g == "All" {
			targets = nil
			break
		}
		targets = append(targets, g)
	}

	sb.WriteString("【生成结果摘要】\n")
	var pendingInTargets []pendingField
	targetSet := map[string]bool{}
	for _, t := range targets {
		targetSet[t] = true
	}
	for _, grp := range m.Groups {
		if len(targetSet) > 0 && !targetSet[grp.Name] {
			continue
		}
		sb.WriteString(fmt.Sprintf("- %s %s：接口 %d 个，真实采样 %d，未采样 %d，待补充字段 %d，文档：%s\n",
			grp.Name, grp.Comment, grp.ApiCount, grp.Sampled, grp.NotSampled, grp.PendingCount,
			filepath.Join(docsDir, entry, grp.File)))
	}
	for _, p := range m.Pending {
		if len(targetSet) == 0 || targetSet[groupOfPath(p.Path)] {
			pendingInTargets = append(pendingInTargets, p)
		}
	}

	sb.WriteString("\n【待补充字段清单】\n")
	if len(pendingInTargets) == 0 {
		sb.WriteString("无（该范围出参字段含义已完整）\n")
	} else {
		for _, p := range pendingInTargets {
			sb.WriteString(fmt.Sprintf("- 接口 %s 字段 %s\n", p.Path, p.Field))
		}
	}

	sb.WriteString("\n【下一步指令】\n")
	if len(pendingInTargets) > 0 {
		sb.WriteString("请通过 mcp dbx 连接本地开发 mysql（数据库名以 config/gorm_v2.yml 为准），结合各接口的出参字段名与所在业务模块，从数据库表字段注释提取核心含义（枚举字段列出枚举值）；结果写入 docs-api/" + entry + "/field-notes.yml 后再次调用 gen_api 重新生成。只读取数据库，不修改任何数据与后端业务代码。\n")
	} else {
		sb.WriteString("该路由组接口文档已完整，前端可通过 query_api 查询。\n")
	}
	if hint := staleHint(entry); hint != "" {
		sb.WriteString("\n" + hint + "\n")
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: sb.String()}}}, nil, nil
}

func groupOfPath(apiPath string) string {
	trimmed := strings.Trim(apiPath, "/")
	if trimmed == "" {
		return "root"
	}
	parts := strings.Split(trimmed, "/")
	if len(parts) >= 2 {
		// /admin/<group>/<action> → <group>；根路径 → 首段
		if parts[0] == "admin" && len(parts) >= 3 {
			return parts[1]
		}
		return parts[0]
	}
	return parts[0]
}

// ---------- 工具 2：list_groups ----------

type listGroupsIn struct {
	Entry *string `json:"entry,omitempty" jsonschema:"入口类型：web/api/grpc（可选，默认 web）"`
}

func handleListGroups(ctx context.Context, req *mcp.CallToolRequest, in listGroupsIn) (*mcp.CallToolResult, any, error) {
	entry, err := entryPtr(in.Entry)
	if err != nil {
		return nil, nil, err
	}
	m, err := loadManifest(entry)
	if err != nil {
		return nil, nil, err
	}
	var sb strings.Builder
	sb.WriteString("project_key：" + m.ProjectKey + "（入口：" + entry + "）\n")
	sb.WriteString("MCP 名称：" + m.McpName + "\n")
	sb.WriteString("数据生成时间：" + m.GeneratedAt + "\n")
	if hint := staleHint(entry); hint != "" {
		sb.WriteString(hint + "\n")
	}
	sb.WriteString(fmt.Sprintf("\n共 %d 个路由组（按采集顺序）：\n", len(m.Groups)))
	for i, grp := range m.Groups {
		sb.WriteString(fmt.Sprintf("%d. %s %s（接口 %d 个，生成时间 %s）\n",
			i+1, grp.Name, grp.Comment, grp.ApiCount, grp.GeneratedAt))
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: sb.String()}}}, nil, nil
}

// ---------- 工具 3：query_api ----------

type queryApiIn struct {
	Entry string `json:"entry" jsonschema:"项目入口：web/api/grpc（必填）"`
	Api   string `json:"api" jsonschema:"具体接口关键词，即前端请求路径，如 /system_menu/edit 或 system_menu/get_by_fid（必填）"`
}

type matchedApi struct {
	grp manifestGroup
	api manifestApi
}

// matchApis 按关键词匹配接口：优先精确匹配（路径相等或以 /关键词 结尾，
// 因此前端路径 /system_menu/edit 可命中实际路由 /admin/system_menu/edit），
// 无精确结果时退化为包含匹配（支持模糊关键词）。
func matchApis(m *manifest, keyword string) []matchedApi {
	kw := strings.ToLower(strings.Trim(strings.TrimSpace(keyword), "/"))
	// 防御：若关键词误带了 ? 追加的查询参数，截掉后再匹配
	if i := strings.IndexByte(kw, '?'); i >= 0 {
		kw = strings.TrimRight(kw[:i], "/")
	}
	var exact, partial []matchedApi
	for _, grp := range m.Groups {
		for _, api := range grp.Apis {
			p := strings.ToLower(strings.Trim(api.Path, "/"))
			ma := matchedApi{grp: grp, api: api}
			switch {
			case p == kw || strings.HasSuffix(p, "/"+kw):
				exact = append(exact, ma)
			case strings.Contains(p, kw):
				partial = append(partial, ma)
			}
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return partial
}

// extractApiSection 按锚点从路由组文档中截取单个接口的文档片段
// （从该接口锚点行到下一个锚点行或文件结尾）
func extractApiSection(data string, anchor string) (string, bool) {
	startMark := `<a id="` + anchor + `"></a>`
	start := strings.Index(data, startMark)
	if start < 0 {
		return "", false
	}
	end := strings.Index(data[start:], "\n<a id=\"")
	if end < 0 {
		end = len(data) - start
	}
	return strings.TrimRight(data[start:start+end], "\r\n \t"), true
}

func handleQueryApi(ctx context.Context, req *mcp.CallToolRequest, in queryApiIn) (*mcp.CallToolResult, any, error) {
	entry, err := normalizeEntry(in.Entry)
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(in.Entry) == "" {
		return nil, nil, fmt.Errorf("entry 必填：项目入口，只允许 web、api、grpc")
	}
	api := strings.TrimSpace(in.Api)
	if api == "" {
		return nil, nil, fmt.Errorf("api 必填：具体接口关键词，如 /system_menu/edit")
	}
	m, err := loadManifest(entry)
	if err != nil {
		return nil, nil, err
	}

	matches := matchApis(m, api)
	if len(matches) == 0 {
		// 未命中：列出全部接口路径，提示核实关键词或调用 gen_api
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("未在入口 %s 中找到匹配 %q 的接口。\n\n全部可用接口路径（路由组【路径】：\n", entry, api))
		for _, grp := range m.Groups {
			paths := make([]string, 0, len(grp.Apis))
			for _, a := range grp.Apis {
				paths = append(paths, a.Path)
			}
			sort.Strings(paths)
			sb.WriteString(fmt.Sprintf("- %s %s：%s\n", grp.Name, grp.Comment, strings.Join(paths, "、")))
		}
		sb.WriteString("\n请核实接口关键词后重试；若文档尚未生成，可调用 gen_api 生成。")
		return nil, nil, fmt.Errorf("%s", sb.String())
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("project_key：%s（入口：%s）\n", m.ProjectKey, entry))
	sb.WriteString("数据生成时间：" + m.GeneratedAt + "\n")
	if hint := staleHint(entry); hint != "" {
		sb.WriteString(hint + "\n")
	}
	sb.WriteString(fmt.Sprintf("匹配到 %d 个接口：\n", len(matches)))
	for _, mt := range matches {
		data, err := os.ReadFile(filepath.Join(docsDir, entry, mt.grp.File))
		if err != nil {
			sb.WriteString(fmt.Sprintf("\n===== %s%s =====\n文档读取失败：%v（可调用 gen_api 重新生成）\n", mt.grp.Name, mt.api.Path, err))
			continue
		}
		section, ok := extractApiSection(string(data), mt.api.Anchor)
		if !ok {
			sb.WriteString(fmt.Sprintf("\n===== %s%s =====\n文档片段定位失败（锚点缺失），可调用 gen_api 重新生成\n", mt.grp.Name, mt.api.Path))
			continue
		}
		sb.WriteString(fmt.Sprintf("\n===== 路由组：%s，接口：%s =====\n\n%s\n", mt.grp.Name, mt.api.Path, section))
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: sb.String()}}}, nil, nil
}
