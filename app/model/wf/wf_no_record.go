package wf

import (
	"fmt"
	"goskeleton/app/model"
)

func CreateWfNoRecordModel(sqlType string) *WfNoRecordModel {
	return &WfNoRecordModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

// 设置流程统一的编码、存储表
type WfNoRecordModel struct {
	model.BaseModel
	WfCode string `json:"wf_code"`
	Reamrk string `json:"reamrk"`
	CurNo  int64  `json:"cur_no"`
}

func (w *WfNoRecordModel) TableName() string {
	return "tb_wf_no_record"
}

func (w *WfNoRecordModel) GetWfNo(wfCode string) string {
	var item = w.GetOne(wfCode)
	if item != nil && item.Id > 0 {
		w.UpdateData(item.Id, item.CurNo)
		return "wf-" + w.WfCode + "-" + fmt.Sprintf("%06d", item.CurNo+1)
	} else {
		w.InsertData(wfCode, 1, "")
	}
	return "wf-" + wfCode + "-" + fmt.Sprintf("%06d", 1)
}

func (w *WfNoRecordModel) GetOne(wfCode string) *WfNoRecordModel {
	var tmmModel = WfNoRecordModel{}
	if w.Debug().Where("wf_code=?", wfCode).First(&tmmModel).Error == nil {
		return &tmmModel
	}
	return nil
}

func (w *WfNoRecordModel) InsertData(wfCode string, curNo int64, reamrk string) bool {
	var tmmModel = WfNoRecordModel{
		WfCode: wfCode,
		CurNo:  curNo,
		Reamrk: reamrk,
	}
	if w.Create(&tmmModel).Error == nil {
		return true
	}
	return false
}

func (w *WfNoRecordModel) UpdateData(id, curNo int64) bool {
	sql := "UPDATE tb_wf_no_record SET cur_no=? WHERE id=?"
	if w.Exec(sql, curNo+1, id).Error == nil {
		return true
	}
	return false
}
