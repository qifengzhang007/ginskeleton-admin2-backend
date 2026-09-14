package wf

import (
	"ginskeleton/app/model"
)

func CreateWfApproveStepHisFactory(sqlType string) *WfApproveStepHisModel {
	return &WfApproveStepHisModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

type WfApproveStepHisModel struct {
	model.BaseModel
	WfApproveNo     string `json:"wf_approve_no"`
	WfNodeType      string `json:"wf_node_type"`
	WfNodeId        string `json:"wf_node_id"`
	WfCurNodeTitle  string `json:"wf_cur_node_title"`
	IsView          int    `json:"is_view"`
	FkApproveUserId int64  `json:"fk_approve_user_id"`
	ApproveAction   string `json:"approve_action"`
	ApproveIdeas    string `json:"approve_ideas"`
}

func (w *WfApproveStepHisModel) TableName() string {
	return "tb_wf_approve_step_history"
}

// 流程抄送给其他人
func (w *WfApproveStepHisModel) WfFinishNotice(wfApproveNo, wfNodeId, mention_user_ids string, wfApproveStepCurrentId int64) bool {
	sql := `
	update  tb_wf_approve_step_history set mention_user_ids=concat_ws(',',nullif(mention_user_ids,''),? ) where   wf_approve_no=?  and     fk_wf_approve_step_current_id=?  and  wf_node_id=?
	`
	if w.Exec(sql, mention_user_ids, wfApproveNo, wfApproveStepCurrentId, wfNodeId).Error != nil {
		return false
	}
	// 查询本次抄送对应的历史步骤id，写入被知会人的未读消息记录
	var historyId int64
	_ = w.Raw(`
	select  id  from  tb_wf_approve_step_history  where  wf_approve_no=?  and  fk_wf_approve_step_current_id=?  and  wf_node_id=?  order  by  id  desc  limit  1
	`, wfApproveNo, wfApproveStepCurrentId, wfNodeId).First(&historyId)
	if historyId > 0 && !CreateWfApproveStepHisMentionMsgFactory("").SyncMentionUnread(wfApproveNo, historyId, mention_user_ids) {
		return false
	}
	return true
}

// 流程抄送以后记录接收人的阅读情况：将该流程编号下属于该用户的知会消息全部置为已读
// tudo  2026 09 11
func (w *WfApproveStepHisModel) ReadedNotice(wfApproveNo string, mentionUserId int64) bool {
	return CreateWfApproveStepHisMentionMsgFactory("").ReadMentionMsgByApproveNo(wfApproveNo, mentionUserId)
}
