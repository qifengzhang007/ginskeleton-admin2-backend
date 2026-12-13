package wf_approve

import (
	"encoding/base64"
	"strconv"
	"strings"
	"unicode/utf16"
)

// sqlDecode 将前端 sqlEncodeString 编码后的 sql 表达式还原为 sql 明文。
//
// 前端编码规则：
//  1. 逐个取 sql 的 UTF-16 码元(charCodeAt)，用英文逗号拼接成纯数字文本；
//  2. 对数字文本执行 btoa(base64)，再转换为 base64url（RFC 4648 §5，去掉 = 填充），
//     使结果只包含 [A-Za-z0-9_-]，在 JSON、form-urlencoded、URL 中均无需额外转义。
//
// 因此解码顺序为：base64url 解码 -> 按英文逗号切分 -> 逐个转回 UTF-16 码元 -> 组合成字符串。
// 同时兼容旧版前端直接输出的标准 base64，便于前后端平滑升级。
// 空字符串原样返回；密文不是合法编码或包含非数字片段时返回空字符串（失败即关闭，
// 避免把非法内容误当作 sql 明文继续执行）。
func sqlDecode(encodeSqlExpr string) string {
	if encodeSqlExpr == "" {
		return ""
	}

	encoded := strings.TrimSpace(encodeSqlExpr)
	// 新版 base64url 无填充；旧版标准 base64 可能带填充。按顺序尝试，兼容两种格式。
	encodings := [...]*base64.Encoding{
		base64.RawURLEncoding,
		base64.URLEncoding,
		base64.RawStdEncoding,
		base64.StdEncoding,
	}
	var (
		asciiBytes []byte
		err        error
	)
	for _, encoding := range encodings {
		if asciiBytes, err = encoding.DecodeString(encoded); err == nil {
			break
		}
	}
	if err != nil {
		return ""
	}
	if len(asciiBytes) == 0 {
		return ""
	}

	// 与前端 asciiText.split(',') 对齐。
	codeTexts := strings.Split(string(asciiBytes), ",")
	codeUnits := make([]uint16, 0, len(codeTexts))
	for _, codeText := range codeTexts {
		// 前端 charCodeAt 的取值范围是 0~65535，使用 bitSize=16 可同时拒绝负数、
		// 空片段和超出 UTF-16 范围的值，避免 uint16 截断后还原出错误字符。
		code, err := strconv.ParseUint(strings.TrimSpace(codeText), 10, 16)
		if err != nil {
			return ""
		}
		codeUnits = append(codeUnits, uint16(code))
	}

	return string(utf16.Decode(codeUnits))
}
