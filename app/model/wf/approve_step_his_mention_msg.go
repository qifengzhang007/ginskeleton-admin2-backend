package wf

import (
	"ginskeleton/app/model"
	"strconv"
	"strings"
)

func CreateWfApproveStepHisMentionMsgFactory(sqlType string) *WfApproveStepHisMentionMsgModel {
	return &WfApproveStepHisMentionMsgModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

// 流程审批历史步骤 - 知会/抄送消息未读、已读记录
type WfApproveStepHisMentionMsgModel struct {
	model.BaseModel
	WfApproveNo              string `json:"wf_approve_no"`
	FkWfApproveStepHistoryId int64  `json:"fk_wf_approve_step_history_id"`
	FkUsersId                int64  `json:"fk_users_id"`
	IsRead                   int    `json:"is_read"`
	ReadAt                   string `json:"read_at"`
}

func (w *WfApproveStepHisMentionMsgModel) TableName() string {
	return "tb_wf_approve_step_his_mention_mgs"
}

// 知会/抄送发生后，为每个被知会人写入未读消息记录（同一用户被重复知会时重置为未读）
func (w *WfApproveStepHisMentionMsgModel) SyncMentionUnread(wfApproveNo string, historyId int64, mentionUserIds string) bool {
	if historyId <= 0 {
		return false
	}
	userIds := splitMentionUserIds(mentionUserIds)
	if len(userIds) == 0 {
		return true
	}
	sql := `
	insert  into  tb_wf_approve_step_his_mention_mgs(wf_approve_no,fk_wf_approve_step_history_id,fk_users_id,is_read,read_at)
	values(?,?,?,0,null)
	on  duplicate  key  update  is_read=0,read_at=null
	`
	for _, userId := range userIds {
		if err := w.Exec(sql, wfApproveNo, historyId, userId).Error; err != nil {
			return false
		}
	}
	return true
}

// 用户阅读流程后，将该流程编号下属于该用户的全部知会消息置为已读
func (w *WfApproveStepHisMentionMsgModel) ReadMentionMsgByApproveNo(wfApproveNo string, userId int64) bool {
	sql := `
	update  tb_wf_approve_step_his_mention_mgs  set  is_read=1,read_at=now(),updated_at=now()
	where  wf_approve_no=?  and  fk_users_id=?  and  is_read=0
	`
	return w.Exec(sql, wfApproveNo, userId).Error == nil
}

// 解析抄送/知会的用户id串(如 "14,3")：按逗号拆分、去重、过滤非法值
func splitMentionUserIds(mentionUserIds string) (userIds []int64) {
	exists := make(map[int64]struct{})
	for _, item := range strings.Split(mentionUserIds, ",") {
		userId, err := strconv.ParseInt(strings.TrimSpace(item), 10, 64)
		if err != nil || userId <= 0 {
			continue
		}
		if _, ok := exists[userId]; ok {
			continue
		}
		exists[userId] = struct{}{}
		userIds = append(userIds, userId)
	}
	return
}
