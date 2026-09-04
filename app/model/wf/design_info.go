package wf

import (
	"ginskeleton/app/model"
	"ginskeleton/app/utils/data_bind"

	"github.com/gin-gonic/gin"
)

func CreateWfDesignInfoFactory(sqlType string) *WfDesignInfoModel {
	return &WfDesignInfoModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

type WfDesignInfoModel struct {
	model.BaseModel
	WfNo          string `json:"wf_no"`
	WfName        string `json:"wf_name"`
	WfVersion     string `json:"wf_version"`
	PageName      string `json:"page_name"`
	PageCode      string `json:"page_code"`
	Status        int    `json:"status"`
	Remark        string `json:"remark"`
	FkAddUserId   int    `json:"fk_add_user_id"`
	FkAddUserName string `json:"fk_add_user_name"`
	WfGraph       string `json:"wf_graph"`
	WfNodeSet     string `json:"wf_nodeset"`
}

func (w *WfDesignInfoModel) TableName() string {
	return "tb_wf_design_info"
}

func (w *WfDesignInfoModel) GetCount(wfNoOrName, pageNameOrCode, wfVer string) (count int64) {
	w.Model(w).Select("id").Where("(wf_no like  ?  OR wf_name like  ?)  AND  (page_name  like   ?  OR  page_code  like  ?)  AND (wf_version like ?)",
		"%"+wfNoOrName+"%", "%"+wfNoOrName+"%", "%"+pageNameOrCode+"%", "%"+pageNameOrCode+"%", "%"+wfVer+"%").Count(&count)
	return
}

// 查询
func (w *WfDesignInfoModel) List(wfNoOrName, pageNameOrCode, wfVer string, limitStart, limit int) (counts int64, list []WfDesignInfoList) {
	if counts = w.GetCount(wfNoOrName, pageNameOrCode, wfVer); counts > 0 {
		sql := `
			SELECT   
			a.id,a.wf_no,a.wf_name,a.wf_version,a.page_name,a.page_code,a.status,a.remark,a.fk_add_user_id,a.created_at , a.updated_at,b.real_name  as  fk_add_user_name
			FROM  tb_wf_design_info  a left join  tb_users  b ON  a.fk_add_user_id=b.id 
			WHERE   (a.wf_no  LIKE   ?   OR  a.wf_name  LIKE  ?)  AND  (a.page_name  LIKE  ?  OR  a.page_code  LIKE  ?)  
			        AND  (a.wf_version like ?)
			ORDER  BY a.id DESC
			LIMIT ? , ?
	`
		_ = w.Raw(sql, "%"+wfNoOrName+"%", "%"+wfNoOrName+"%", "%"+pageNameOrCode+"%", "%"+pageNameOrCode+"%", "%"+wfVer+"%", limitStart, limit).Find(&list)
	}
	return
}

// 查询单条
func (w *WfDesignInfoModel) One(id int) (item WfDesignInfoModel) {
	sql := `
		SELECT   
		a.*  ,b.real_name  AS   fk_add_user_name
		FROM  tb_wf_design_info  a LEFT  JOIN  tb_users  b ON  a.fk_add_user_id=b.id  WHERE   a.id = ?
	`
	_ = w.Raw(sql, id).First(&item)
	return
}

// 查询单条-通过流程编码查询
func (w *WfDesignInfoModel) OneByPageCode(wfPageCode string) (item WfDesignInfoModel) {
	sql := `
		SELECT   
		a.*  ,b.real_name  AS   fk_add_user_name
		FROM  tb_wf_design_info  a
		LEFT  JOIN  tb_users  b ON  a.fk_add_user_id=b.id  
		WHERE  
		a.page_code = ?
		and a.status=1
		ORDER BY a.wf_version  DESC
		limit 1
	`
	_ = w.Raw(sql, wfPageCode).First(&item)
	return
}

// 新增
func (w *WfDesignInfoModel) InsertData(ctx *gin.Context) bool {
	var tmpM WfDesignInfoModel
	if err := data_bind.ShouldBindFormDataToModel(ctx, &tmpM); err == nil {
		if res := w.Omit("FkAddUserName").Create(&tmpM); res.Error == nil {
			return true
		}
	}
	return false
}

// 复制一条记录
func (w *WfDesignInfoModel) CopyData(id int) bool {
	sql := `
	INSERT   INTO  tb_wf_design_info(wf_no,wf_name,wf_version,page_name,page_code,STATUS,remark,fk_add_user_id,wf_graph,wf_node_set)	
	SELECT  
	a.wf_no,CONCAT(a.wf_name,'-复制') AS wf_name ,CONCAT(a.wf_version,'-复制')  AS   wf_version, a.page_name,	a.page_code,0  AS   STATUS,'复制数据请及时修改流程名称与版本号'  AS    remark,
	a.fk_add_user_id,a.wf_graph,a.wf_node_set
	FROM   tb_wf_design_info a  WHERE  a.id=?
	`
	if w.Exec(sql, id).Error != nil {
		return false
	}
	return true
}

// 更新
func (w *WfDesignInfoModel) UpdateData(ctx *gin.Context, isUpdateExecutingWfTpl int) bool {
	var tmpM WfDesignInfoModel
	if err := data_bind.ShouldBindFormDataToModel(ctx, &tmpM); err == nil {
		if res := w.Omit("CreatedAt", "FkAddUserName").Save(&tmpM); res.Error == nil {
			// 判断是否需要更新执行中的流程模板状态
			if isUpdateExecutingWfTpl == 1 {
				// 更新执行中的流程模板状态
				sql := `
				update  
				tb_wf_approve_step_current_rela_full_graph a left  join  tb_wf_design_info  b  on  a.wf_no=b.wf_no  
				set  a.wf_graph=b.wf_graph ,  a.wf_node_set=b.wf_node_set, a.updated_at=NOW()
				where
				a.wf_version=b.wf_version and  a.page_code=b.page_code
				and  a.status=0
				and  a.wf_no=?
				`
				_ = w.Exec(sql, tmpM.WfNo)
			}

			return true
		}
	}
	return false
}

// 删除
func (w *WfDesignInfoModel) DeleteData(ids string) bool {
	if w.Where("FIND_IN_SET(id,?)", ids).Delete(w).Error == nil {
		return true
	}
	return false
}
