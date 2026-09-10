package operate_log

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/middleware/my_jwt"
	"ginskeleton/app/model/operate_log"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	maxBodyBytes   = 64 * 1024 // 记录的 body 参数最大长度，超出部分截断（只影响记录，不影响参数回写）
	maxMultipartMb = 32 << 20  // multipart 表单解析的内存阈值，与 gin 保持一致
	maskValue      = "***"     // 敏感字段替换后的值
)

// sensitiveKeys 敏感字段脱敏列表（key 统一转小写后比对，命中即替换为 ***）
var sensitiveKeys = map[string]struct{}{
	"pass":          {},
	"password":      {},
	"old_pass":      {},
	"new_pass":      {},
	"confirm_pass":  {},
	"repass":        {},
	"repassword":    {},
	"token":         {},
	"authorization": {},
}

// OperateLog 操作审计日志中间件
// 使用说明：
//
//	1.必须挂在 CheckTokenAuth 之后，才能获取当前登录用户信息
//	2.只记录写操作（POST/PUT/DELETE/PATCH），GET/HEAD/OPTIONS 查询不记录
//	3.只记录操作成功的请求（响应状态码 200），参数验证器未通过、业务处理失败的请求不记录
//	4.c.Request.Body 是一次性流，读取后必须回写，才能保证后续验证器 ShouldBind、ShouldBindJSON 正常绑定参数
//	5.必须挂在参数验证器之前（中间件读取 body 时参数还未被消费）；写库为异步 goroutine，不阻塞请求
func RecordOperate() gin.HandlerFunc {
	return func(context *gin.Context) {
		// 只记录写操作，查询类请求直接放行
		switch context.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			context.Next()
			return
		}

		// 1.读取并缓存请求参数（必须在 c.Next() 之前，body 只能读取一次，读取后立即回写）
		queryParams, bodyParams := captureParams(context)

		// 2.继续执行后续处理（casbin 验证、验证器、控制器等）
		context.Next()

		// 3.收集审计日志数据（此时用户信息已由 CheckTokenAuth 写入 context，响应状态码已生成）
		logItem := operate_log.OperateLogModel{
			Method:      context.Request.Method,
			Path:        context.Request.URL.Path,
			QueryParams: queryParams,
			BodyParams:  bodyParams,
			Ip:          context.ClientIP(),
			UserAgent:   context.Request.UserAgent(),
			HttpStatus:  context.Writer.Status(),
		}
		// 获取当前登录用户信息（OperateLog 必须挂在 CheckTokenAuth 之后；使用 Get 避免 key 不存在时 panic）
		tokenKey := variable.ConfigYml.GetString("Token.BindContextKeyName")
		if currentUser, exist := context.Get(tokenKey); exist {
			if claims, ok := currentUser.(my_jwt.CustomClaims); ok {
				logItem.UserId = claims.UserId
				logItem.UserName = claims.Name
			}
		}

		// 4.异步写入数据库（注意：goroutine 中不能使用 gin.Context，必须值拷贝后传递）
		go func(item operate_log.OperateLogModel) {
			defer func() {
				if err := recover(); err != nil {
					variable.ZapLog.Error("OperateLog 中间件异步写库发生panic", zap.Any("error", err))
				}
			}()
			operate_log.CreateOperateLogFactory("").Create(&item)
		}(logItem)
	}
}

// captureParams 读取请求的 url、form、body 参数（脱敏后 json 字符串）
func captureParams(context *gin.Context) (queryParams, bodyParams string) {
	// 1.1 URL 查询参数
	if query := context.Request.URL.Query(); len(query) > 0 {
		if data, err := json.Marshal(maskStringSliceMap(query)); err == nil {
			queryParams = string(data)
		}
	}

	// 1.2 body 参数
	contentType := context.Request.Header.Get("Content-Type")
	if strings.Contains(contentType, "multipart/form-data") {
		// multipart 表单：解析后只记录非文件字段（解析结果 gin 后续 ShouldBind 会自动复用，不需要回写 body）
		if err := context.Request.ParseMultipartForm(maxMultipartMb); err == nil && context.Request.MultipartForm != nil {
			if len(context.Request.MultipartForm.Value) > 0 {
				values := make(map[string]string, len(context.Request.MultipartForm.Value))
				for k, v := range context.Request.MultipartForm.Value {
					if isSensitive(k) {
						values[k] = maskValue
					} else {
						values[k] = strings.Join(v, ",")
					}
				}
				if data, err := json.Marshal(values); err == nil {
					bodyParams = string(data)
				}
			}
		}
	} else if context.Request.Body != nil {
		// json、x-www-form-urlencoded 等文本格式：读取原始 body 文本
		bodyBytes, err := io.ReadAll(context.Request.Body)
		_ = context.Request.Body.Close()
		// 关键：立即回写原始 body（必须是完整原始字节），供后续 ShouldBind、ShouldBindJSON 继续绑定参数
		context.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		if err == nil {
			// 截断只针对记录字符串，不影响回写
			if len(bodyBytes) > maxBodyBytes {
				bodyBytes = bodyBytes[:maxBodyBytes]
			}
			bodyParams = maskBodyParams(string(bodyBytes))
		}
	}
	return queryParams, bodyParams
}

// maskBodyParams 对文本类 body 参数脱敏：优先按照 json 解析，其次按照 url 表单格式解析，都失败则记录原始文本
func maskBodyParams(body string) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}
	// 情况1：json 格式（{"user_name":"张三","pass":"123456"}）
	var jsonParams interface{}
	if err := json.Unmarshal([]byte(body), &jsonParams); err == nil {
		if data, err := json.Marshal(maskJsonValue(jsonParams)); err == nil {
			return string(data)
		}
		return body
	}
	// 情况2：url 表单格式（user_name=张三&pass=123456），必须包含 = 或 & 才尝试按表单解析，防止普通文本被误解析
	if strings.Contains(body, "=") || strings.Contains(body, "&") {
		if values, err := url.ParseQuery(body); err == nil && len(values) > 0 {
			if data, err := json.Marshal(maskStringSliceMap(values)); err == nil {
				return string(data)
			}
		}
	}
	// 情况3：其他格式，直接记录原始文本
	return body
}

// maskStringSliceMap 对 url.Values 类型（url 查询参数、表单参数）脱敏
func maskStringSliceMap(values url.Values) map[string]interface{} {
	masked := make(map[string]interface{}, len(values))
	for k, v := range values {
		if isSensitive(k) {
			masked[k] = maskValue
		} else {
			masked[k] = strings.Join(v, ",")
		}
	}
	return masked
}

// maskJsonValue 递归脱敏 json 解析出来的任意结构（支持嵌套对象、数组）
func maskJsonValue(value interface{}) interface{} {
	switch val := value.(type) {
	case map[string]interface{}:
		masked := make(map[string]interface{}, len(val))
		for k, item := range val {
			if isSensitive(k) {
				masked[k] = maskValue
			} else {
				masked[k] = maskJsonValue(item)
			}
		}
		return masked
	case []interface{}:
		masked := make([]interface{}, len(val))
		for i, item := range val {
			masked[i] = maskJsonValue(item)
		}
		return masked
	default:
		return value
	}
}

// isSensitive 判断字段名是否属于敏感字段（统一转小写比对）
func isSensitive(key string) bool {
	_, ok := sensitiveKeys[strings.ToLower(strings.TrimSpace(key))]
	return ok
}
