package business_rela_wf

import (
	"fmt"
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
	Title         string  `json:"title"`
	Type          int     `json:"type"`
	Status        int     `json:"status"` // 状态——1=创建;2=审批中;3=被退回;4= 审批通过 ;999=流程中止
	StartDatetime string  `json:"start_datetime"`
	EndDatetime   string  `json:"end_datetime"`
	RequestRange  float64 `json:"request_range"`
	Reason        string  `json:"reason"`
	Remark        string  `json:"remark"`
	// ↓ ↓ ↓ 下面的字段，主要是工作流审批时需要  ↓ ↓ ↓
	FormPageCode     string `json:"form_page_code"`
	ApproveNo        string `json:"approve_no"`
	ApproveCurNode   string `json:"approve_cur_node"`
	WfIsStarted      int    `json:"wf_is_started"`
	WfCommitUserId   int    `json:"wf_commit_user_id"`
	WfCommitUserInfo string `json:"wf_commit_user_info"`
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

// 查询（根据关键词模糊查询）
// @ id>0 ，根据id只查询一条记录，id=0时，根据参数中设置的条件查询多条记录
func (l *LeaveRequestModel) List(id int, title string, limitStart, limitItems int) (totalCounts int64, list []LeaveRequestModelList) {
	// 需要查询单条  + 多条件查询，sql查询公共部分提取出来
	sql := `
			SELECT a.id, cast(a.id as  char) as  form_id_uuid, a.title,a.type,
			(case a.type  when 1 then '事假' when  2 then  '病假' when  3 then  '调休'  
			when  4 then  '年假' when  999 then  '产假' else  '未定义(未知状态)'end) as type_name,
			a.status,
			(case a.status  when 1 then '创建' when  2 then  '审批中' when  3 then  '被退回'  
			when  4 then  '审批完成' when  999 then  '流程中止' else  '未定义(未知状态)'end) as status_name,
			a.start_datetime, a.end_datetime, a.request_range, a.reason, a.remark,
			a.form_page_code,a.approve_no, a.approve_cur_node, a.wf_is_started, a.wf_commit_user_id, a.wf_commit_user_info,
			a.created_at, a.updated_at
			FROM tb_leave_request_wf a 
		`
	// 如果id > 0, 说明是根据id查询单条记录
	if id > 0 {
		// 注意： 拼接sql条件时增加空格，避免和前半部分直接拼接，导致sql格式错误
		sql += ` WHERE a.id=?`
		if res := l.Raw(sql, id).Find(&list); res.RowsAffected > 0 {
			return 1, list
		}
	} else {
		// 当id=0时，根据其他条件查询列表数据
		totalCounts = l.getCounts(title)
		if totalCounts > 0 {
			sql += ` 
			WHERE (a.title LIKE ? OR a.reason LIKE ?) 
			ORDER BY  a.id DESC
			LIMIT ?,?
		`
			if res := l.Raw(sql, "%"+title+"%", "%"+title+"%", limitStart, limitItems).Find(&list); res.RowsAffected > 0 {
				return totalCounts, list
			}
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
// @return bool, int ， 分别表示更新结果和最新Id
func (l *LeaveRequestModel) UpdateData(c *gin.Context) (bool, int64) {
	var tmp LeaveRequestModel
	if err := data_bind.ShouldBindFormDataToModel(c, &tmp); err == nil {
		// Omit 表示忽略指定字段(CreatedAt)，其他字段全量更新
		if res := l.Omit("CreatedAt").Save(&tmp); res.Error != nil {
			fmt.Println("更新结果：", tmp)
			variable.ZapLog.Error("LeaveRequestModel 数据修改出错", zap.Error(res.Error))
		} else {
			return true, tmp.Id
		}
	} else {
		variable.ZapLog.Error("LeaveRequestModel 数据绑定出错", zap.Error(err))
	}
	return false, 0
}

// 删除
func (l *LeaveRequestModel) DeleteData(ids string) bool {
	if l.Where("FIND_IN_SET(id,?)", ids).Delete(l).Error == nil {
		return true
	}
	return false
}
