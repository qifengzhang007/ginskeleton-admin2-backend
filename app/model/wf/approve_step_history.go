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
	update  tb_wf_approve_step_history set mention_user_ids=concat(mention_user_ids,',',? ) where   wf_approve_no=?  and     fk_wf_approve_step_current_id=?  and  wf_node_id=?
	`
	return w.Exec(sql, mention_user_ids, wfApproveNo, wfApproveStepCurrentId, wfNodeId).Error == nil
}

// 流程抄送以后记录接收人的阅读情况
// tudo  2026 09 11
func (w *WfApproveStepHisModel) ReadedNotice(wfApproveNo string, mentionUserId int64) bool {
	sql := `
	 
	`
	return w.Exec(sql, wfApproveNo, mentionUserId).Error == nil
}
