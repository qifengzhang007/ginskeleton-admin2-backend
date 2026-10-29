package index_wait_hand_msg_exclude_users

import (
	"ginskeleton/app/global/variable"
	"ginskeleton/app/model"
	"ginskeleton/app/utils/data_bind"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func CreateExcludeUsersFactory(sqlType string) *ExcludeUsersModel {
	return &ExcludeUsersModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

// 流程待办消息-首页展示时需要排除的人员
type ExcludeUsersModel struct {
	model.BaseModel
	FkUsersIdExclude int    `gorm:"column:fk_users_id_exclude" json:"fk_users_id_exclude"`
	Remark           string `json:"remark"`
}

// 表名
func (e *ExcludeUsersModel) TableName() string {
	return "tb_index_wait_hand_msg_exclude_users"
}

// 查询条数（关键词匹配用户账号、姓名）
func (e *ExcludeUsersModel) GetCount(userName string) (count int64) {
	sql := `
		SELECT count(*) AS counts
		FROM tb_index_wait_hand_msg_exclude_users a
		LEFT JOIN tb_users b ON a.fk_users_id_exclude = b.id
		WHERE (? = '' OR b.user_name LIKE ? OR b.real_name LIKE ?)
	`
	e.Raw(sql, userName, "%"+userName+"%", "%"+userName+"%").First(&count)
	return
}

// 查询列表（关联用户表返回账号、姓名）
func (e *ExcludeUsersModel) List(userName string, limitStart, limit int) (counts int64, list []ExcludeUsersList) {
	counts = e.GetCount(userName)
	if counts == 0 {
		return counts, nil
	}
	sql := `
		SELECT a.id, a.fk_users_id_exclude,
			IFNULL(b.user_name, '') AS user_name,
			IFNULL(b.real_name, '') AS real_name,
			a.remark, a.created_at, a.updated_at
		FROM tb_index_wait_hand_msg_exclude_users a
		LEFT JOIN tb_users b ON a.fk_users_id_exclude = b.id
		WHERE (? = '' OR b.user_name LIKE ? OR b.real_name LIKE ?)
		ORDER BY a.id DESC
		LIMIT ?, ?
	`
	e.Raw(sql, userName, "%"+userName+"%", "%"+userName+"%", limitStart, limit).Find(&list)
	return
}

// 新增
func (e *ExcludeUsersModel) InsertData(c *gin.Context) (bool, string) {
	var tmp ExcludeUsersModel
	if err := data_bind.ShouldBindFormDataToModel(c, &tmp); err != nil {
		variable.ZapLog.Error("ExcludeUsersModel 数据绑定出错", zap.Error(err))
		return false, "请求参数绑定出错"
	}
	if res := e.Create(&tmp); res.Error == nil {
		return true, ""
	}
	return false, "新增失败"
}

// 更新
func (e *ExcludeUsersModel) UpdateData(c *gin.Context) (bool, string) {
	var tmp ExcludeUsersModel
	if err := data_bind.ShouldBindFormDataToModel(c, &tmp); err != nil {
		variable.ZapLog.Error("ExcludeUsersModel 数据绑定出错", zap.Error(err))
		return false, "请求参数绑定出错"
	}
	// Omit 表示忽略指定字段(CreatedAt)，其他字段全量更新
	if res := e.Omit("CreatedAt").Save(&tmp); res.Error == nil {
		return true, ""
	}
	return false, "更新失败"
}

// 删除（支持按照表 id 批量删除，ids 为逗号分隔的字符串）
func (e *ExcludeUsersModel) DeleteData(ids string) bool {
	if res := e.Where("FIND_IN_SET(id, ?)", ids).Delete(e); res.Error == nil {
		return true
	}
	return false
}
