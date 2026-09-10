package auth

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/model/operate_log"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

// 操作审计日志模块

type OperateLog struct {
}

// 1.操作日志列表（支持关键词模糊匹配：用户名、url、form、body 参数）
func (o *OperateLog) List(context *gin.Context) {
	userName := context.GetString(consts.ValidatorPrefix + "user_name")
	url := context.GetString(consts.ValidatorPrefix + "url")
	params := context.GetString(consts.ValidatorPrefix + "params")
	page := context.GetFloat64(consts.ValidatorPrefix + "page")
	limit := context.GetFloat64(consts.ValidatorPrefix + "limit")
	limitStart := (page - 1) * limit

	totalCounts, showList := operate_log.CreateOperateLogFactory("").List(userName, url, params, int(limitStart), int(limit))
	if totalCounts > 0 && showList != nil {
		response.Success(context, consts.CurdStatusOkMsg, gin.H{"count": totalCounts, "data": showList})
	} else {
		response.Fail(context, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}
