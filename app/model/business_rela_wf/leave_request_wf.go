package business_rela_wf

import (
	"ginskeleton/app/global/variable"
	"ginskeleton/app/utils/data_bind"

	"ginskeleton/app/model"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func CreateLeaveRequestFactory(sqlType string) *LeaveRequestModel {
	return &LeaveRequestModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

type LeaveRequestModel struct {
	model.BaseModel
	Title            string  `json:"title"`
	Type             int     `json:"type"`
	Status           int     `json:"status"` // 状态——1=创建;2=审批中;3=被退回;4= 审批通过 ;999=流程中止
	StartDatetime    string  `json:"start_datetime"`
	EndDatetime      string  `json:"end_datetime"`
	RequestRange     float64 `json:"request_range"`
	Reason           string  `json:"reason"`
	Remark           string  `json:"remark"`
	ApproveNo        string  `json:"approve_no"`
	ApproveCurNode   string  `json:"approve_cur_node"`
	WfIsStarted      int     `json:"wf_is_started"`
	WfCommitUserId   int     `json:"wf_commit_user_id"`
	WfCommitUserInfo string  `json:"wf_commit_user_info"`
}

// 表名
func (l *LeaveRequestModel) TableName() string {
	return "tb_leave_request_wf"
}

// 根据关键词查询条数
func (l *LeaveRequestModel) getCounts(keyWords string) (counts int64) {
	sql := "select count(*) as counts from tb_leave_request_wf WHERE (title like ? or reason like ?)"
	if _ = l.Raw(sql, "%"+keyWords+"%", "%"+keyWords+"%").First(&counts); counts > 0 {
		return counts
	} else {
		return 0
	}
}

// 查询单条记录
func (l *LeaveRequestModel) One(id int) (totalCounts int64, temp LeaveRequestModelList) {
	sql := `
			SELECT a.id, a.title,a.type,
			(case a.type  when 1 then '事假' when  2 then  '病假' when  3 then  '调休'  
			when  4 then  '年假' when  999 then  '产假' else  '未定义(未知状态)'end) as type_name,
			a.status,
			(case a.status  when 1 then '创建' when  2 then  '审批中' when  3 then  '被退回'  
			when  4 then  '审批完成' when  999 then  '流程中止' else  '未定义(未知状态)'end) as status_name,
			a.start_datetime, a.end_datetime, a.request_range, a.reason, a.remark,
			a.approve_no, a.approve_cur_node, a.wf_is_started, a.wf_commit_user_id, a.wf_commit_user_info,
			a.created_at, a.updated_at
			FROM tb_leave_request_wf a
			WHERE a.id=?
		`
	if res := l.Raw(sql, id).First(&temp); res.RowsAffected > 0 {
		return 1, temp
	}
	return 0, temp
}

// 查询（根据关键词模糊查询）
func (l *LeaveRequestModel) List(keyWords string, limitStart, limitItems int) (totalCounts int64, temp []LeaveRequestModelList) {
	totalCounts = l.getCounts(keyWords)
	if totalCounts > 0 {
		sql := `
			SELECT a.id, a.title,a.type,
			(case a.type  when 1 then '事假' when  2 then  '病假' when  3 then  '调休'  
			when  4 then  '年假' when  999 then  '产假' else  '未定义(未知状态)'end) as type_name,
			a.status,
			(case a.status  when 1 then '创建' when  2 then  '审批中' when  3 then  '被退回'  
			when  4 then  '审批完成' when  999 then  '流程中止' else  '未定义(未知状态)'end) as status_name,
			a.start_datetime, a.end_datetime, a.request_range, a.reason, a.remark,
			a.approve_no, a.approve_cur_node, a.wf_is_started, a.wf_commit_user_id, a.wf_commit_user_info,
			a.created_at, a.updated_at
			FROM tb_leave_request_wf a
			WHERE (a.title LIKE ? OR a.reason LIKE ?) 
			ORDER BY  a.id DESC
			LIMIT ?,?
		`
		if res := l.Raw(sql, "%"+keyWords+"%", "%"+keyWords+"%", limitStart, limitItems).Find(&temp); res.RowsAffected > 0 {
			return totalCounts, temp
		} else {
			return totalCounts, nil
		}
	}
	return 0, nil
}

// 新增
func (l *LeaveRequestModel) InsertData(c *gin.Context) bool {
	var tmp LeaveRequestModel
	if err := data_bind.ShouldBindFormDataToModel(c, &tmp); err == nil {
		if res := l.Create(&tmp); res.Error == nil {
			return true
		} else {
			variable.ZapLog.Error("LeaveRequestModel 数据新增出错", zap.Error(res.Error))
		}
	} else {
		variable.ZapLog.Error("LeaveRequestModel 数据绑定出错", zap.Error(err))
	}
	return false
}

// 更新
func (l *LeaveRequestModel) UpdateData(c *gin.Context) bool {
	var tmp LeaveRequestModel
	if err := data_bind.ShouldBindFormDataToModel(c, &tmp); err == nil {
		// Omit 表示忽略指定字段(CreatedAt)，其他字段全量更新
		if res := l.Omit("CreatedAt").Save(&tmp); res.Error != nil {
			variable.ZapLog.Error("LeaveRequestModel 数据修改出错", zap.Error(res.Error))
		} else {
			return true
		}
	} else {
		variable.ZapLog.Error("LeaveRequestModel 数据绑定出错", zap.Error(err))
	}
	return false
}

// 删除
func (l *LeaveRequestModel) DeleteData(ids string) bool {
	if l.Where("FIND_IN_SET(id,?)", ids).Delete(l).Error == nil {
		return true
	}
	return false
}
