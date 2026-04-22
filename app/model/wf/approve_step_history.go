package wf

import (
	"ginskeleton/app/model"
	"ginskeleton/app/utils/data_bind"

	"github.com/gin-gonic/gin"
)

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

// 查询历史审批步骤明细 - 所有数据
func (w *WfApproveStepHisModel) List(wfApproveNo string) (list []WfApproveStepHisModel) {
	w.Where("wf_approve_no=?", wfApproveNo).Find(&list)
	return
}

func (w *WfApproveStepHisModel) InsertData(ctx *gin.Context) bool {
	var tmpM WfApproveStepHisModel
	if err := data_bind.ShouldBindFormDataToModel(ctx, &tmpM); err == nil {
		if w.Create(&tmpM).Error == nil {
			return true
		}
	}
	return false
}

func (w *WfApproveStepHisModel) UpdateData(ctx *gin.Context) bool {
	var tmpM WfApproveStepHisModel
	if err := data_bind.ShouldBindFormDataToModel(ctx, &tmpM); err == nil {
		if w.Omit("CreatedAt").Save(&tmpM).Error == nil {
			return true
		}
	}
	return false
}
