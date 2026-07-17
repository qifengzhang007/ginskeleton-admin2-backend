package auth

import (
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/validator/web/auth/post_members/types"
	"ginskeleton/app/model"
	"ginskeleton/app/utils/data_bind"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func CreateAuthPostMembersModelFactory(sqlType string) *AuthPostMembersModel {
	return &AuthPostMembersModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

type AuthPostMembersModel struct {
	model.BaseModel
	FrAuthOrganizationPostId int    `gorm:"column:fr_auth_organization_post_id" json:"org_post_id"`
	FrUserId                 int    `gorm:"column:fr_user_id" json:"user_id"`
	Status                   int    `json:"status"`
	Remark                   string `json:"remark"`
}

// 表名
func (a *AuthPostMembersModel) TableName() string {
	return "tb_auth_post_members"
}

// 查询类
func (a *AuthPostMembersModel) GetCount(postId float64, userName string) (count int64) {
	sql := `SELECT  count(*) as  counts  
			FROM    tb_auth_post_members  a,tb_users  b   
			WHERE a.fr_user_id=b.id  AND   ( a.fr_auth_organization_post_id=?  or 0=?)
			AND ( b.user_name  LIKE ?  or  b.real_name  like  ?)
			`
	a.Raw(sql, postId, postId, "%"+userName+"%", "%"+userName+"%").First(&count)
	return
}
func (a *AuthPostMembersModel) List(postId, limitStart, limits int, userName string) (data []MemberList) {
	sql := `SELECT  a.id, a.fr_auth_organization_post_id AS org_post_id, a.fr_user_id AS user_id,b.user_name,b.real_name,
        	a.is_system_manage,a.status,c.title AS post_name, a.remark, 
			a.created_at,a.updated_at  
			FROM    tb_auth_post_members  a,tb_users  b   ,tb_auth_organization_post  c
			WHERE  a.fr_user_id=b.id  AND c.id=a.fr_auth_organization_post_id
			AND    (a.fr_auth_organization_post_id=? or 0=?)
			AND  ( b.user_name  LIKE ?  or  b.real_name  like  ?)
			LIMIT   ?,?`
	a.Raw(sql, postId, postId, "%"+userName+"%", "%"+userName+"%", limitStart, limits).Find(&data)
	return
}

// 新增
func (a *AuthPostMembersModel) InsertData(c *gin.Context) bool {
	if data, isOk := c.MustGet(variable.PostMemberCreateKey).(types.Create); isOk {
		var tmp AuthPostMembersModel
		if err := data_bind.ShouldBindFormDataToModel(c, &tmp); err == nil {
			var counts int64
			if res := a.Model(a).Where("fr_auth_organization_post_id=? AND  fr_user_id=?", tmp.FrAuthOrganizationPostId, tmp.FrUserId).Count(&counts); res.Error == nil && counts == 0 {
				if res := a.Create(&tmp); res.Error == nil {
					// 将主表id赋值给子表的外键
					for index, _ := range data.HasExtraOrgList {
						data.HasExtraOrgList[index].FkAuthOrganizationPostId = int(tmp.FrAuthOrganizationPostId)
					}
					a.subInsertEdit("insert", data.HasExtraOrgList, "")
					return true
				} else {
					variable.ZapLog.Error("AuthPostMembersModel 新增失败", zap.Error(res.Error))
				}
			} else {
				variable.ZapLog.Warn("AuthPostMembersModel 不允许重复新增")
			}
		} else {
			variable.ZapLog.Warn("AuthPostMembersModel 数据绑定出错", zap.Error(err))
		}
	}

	return false
}

// 修改
func (a *AuthPostMembersModel) UpdateData(c *gin.Context) bool {
	if data, isOk := c.MustGet(variable.PostMemberEditKey).(types.Edit); isOk {
		var tmp AuthPostMembersModel
		if err := data_bind.ShouldBindFormDataToModel(c, &tmp); err == nil {
			// Omit 表示忽略指定字段(CreatedAt)，其他字段全量更新
			if res := a.Omit("CreatedAt").Save(&tmp); res.Error == nil {
				// 将主表id赋值给子表的外键
				for index, _ := range data.HasExtraOrgList {
					// 注意：这里FkAuthOrganizationPostId为当前岗位的id，不是主表id，方便扩展一个岗位以后，相同岗位不需要二次扩展
					data.HasExtraOrgList[index].FkAuthOrganizationPostId = int(tmp.FrAuthOrganizationPostId)
				}
				// 修改子表数据
				a.subInsertEdit("update", data.HasExtraOrgList, data.DelExtraOrgIds)
				return true
			} else {
				variable.ZapLog.Error("AuthPostMembersModel 数据更新出错：", zap.Error(res.Error))
			}
		} else {
			variable.ZapLog.Error("AuthPostMembersModel 数据绑定出错：", zap.Error(err))
		}
	}

	return false
}

// 子表新增、修改
func (a *AuthPostMembersModel) subInsertEdit(action string, data []types.Children, delIds string) {
	// 修改时可能存在已有记录被删除的情况，需要删除已删除的记录
	if delIds != "" {
		a.Table("tb_auth_organization_post_has_data_auth").Where("FIND_IN_SET(id,?)", delIds).Delete(a)
	}
	if len(data) == 0 {
		return
	}
	switch action {
	case "insert":
		a.Table("tb_auth_organization_post_has_data_auth").Create(&data)
	case "update":
		a.Table("tb_auth_organization_post_has_data_auth").Omit("CreatedAt").Save(&data)
	}
}

// 删除
func (a *AuthPostMembersModel) DeleteData(id float64) bool {
	// 至少需要保留一个用户
	var count int64
	a.Model(a).Select("fr_user_id").Where("id=?", id).First(&count)
	if count == 1 {
		return false
	}
	if res := a.Delete(a, id); res.Error == nil {
		// 删除子表数据
		sql := `
			DELETE FROM tb_auth_organization_post_has_data_auth WHERE fk_auth_organization_post_id  in (
			SELECT  fr_auth_organization_post_id  from  tb_auth_post_members  where   id=?
			)
		`
		a.Exec(sql, id)
		return true
	} else {
		variable.ZapLog.Error("AuthPostMembersModel 删除数据出错：", zap.Error(res.Error))
	}
	return false
}

// 修改
func (a *AuthPostMembersModel) GetByUserId(user_id int64) (AuthPostMembersModel []AuthPostMembersModel) {
	a.Where("fr_user_id = ?", user_id).Find(&AuthPostMembersModel)
	return
}

// 查询岗位扩展的额外节点（扩展数据权限使用）
// @orgId 组织机构id，根据组织机构id查询岗位扩展的额外节点
func (a *AuthPostMembersModel) ExtraOrgList(orgId int) (data []ExtraOrgList) {
	sql := `
		SELECT   a.id,a.fk_auth_organization_post_id,a.has_auth_organization_post_id,  a.status,a.remark,b.title AS has_auth_organization_post_name  
		FROM tb_auth_organization_post_has_data_auth a left join tb_auth_organization_post b    on a.has_auth_organization_post_id=b.id 
		WHERE  
		a.fk_auth_organization_post_id=?
	`
	a.Raw(sql, orgId).Find(&data)
	return
}
