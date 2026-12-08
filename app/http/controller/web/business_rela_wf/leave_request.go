package business_rela_wf

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/model/business_rela_wf"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type LeaveRequest struct {
}

// 1.获取单条记录
//func (s *LeaveRequest) One(context *gin.Context) {
//	id := context.GetFloat64(consts.ValidatorPrefix + "id")
//	totalCounts, list := business_rela_wf.CreateLeaveRequestFactory("").List(int(id), "", 0, 0)
//	if totalCounts > 0 {
//		response.Success(context, consts.CurdStatusOkMsg, gin.H{"count": totalCounts, "data": list[0]})
//	} else {
//		response.Fail(context, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
//	}
//}

// 1.请假列表
func (s *LeaveRequest) List(context *gin.Context) {
	title := context.GetString(consts.ValidatorPrefix + "title")
	page := context.GetFloat64(consts.ValidatorPrefix + "page")
	limit := context.GetFloat64(consts.ValidatorPrefix + "limit")
	limitStart := (page - 1) * limit

	totalCounts, showList := business_rela_wf.CreateLeaveRequestFactory("").List(0, title, int(limitStart), int(limit))
	if totalCounts > 0 && showList != nil {
		response.Success(context, consts.CurdStatusOkMsg, gin.H{"count": totalCounts, "data": showList})
	} else {
		response.Fail(context, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}

// 2.请假新增(store)
func (s *LeaveRequest) Create(context *gin.Context) {
	if business_rela_wf.CreateLeaveRequestFactory("").InsertData(context) {
		response.Success(context, consts.CurdStatusOkMsg, "")
	} else {
		response.Fail(context, consts.CurdCreatFailCode, consts.CurdCreatFailMsg+",新增错误", "")
	}
}

// 3.请假更新(update)
func (s *LeaveRequest) Edit(context *gin.Context) {
	if res, id := business_rela_wf.CreateLeaveRequestFactory("").UpdateData(context); res {
		// 凡是需要进行流程审批的表单 model，更新接口，都必须返回主表id
		response.Success(context, consts.CurdStatusOkMsg, gin.H{"id": id})
	} else {
		response.Fail(context, consts.CurdUpdateFailCode, consts.CurdUpdateFailMsg, "")
	}
}

// 4.删除记录
func (s *LeaveRequest) Destroy(context *gin.Context) {
	ids := context.GetString(consts.ValidatorPrefix + "ids")
	if business_rela_wf.CreateLeaveRequestFactory("").DeleteData(ids) {
		response.Success(context, consts.CurdStatusOkMsg, "")
	} else {
		response.Fail(context, consts.CurdDeleteFailCode, consts.CurdDeleteFailMsg, "")
	}
}
