package auth

import (
	"ginskeleton/app/global/variable"
	"ginskeleton/app/model"
	"sort"
	"strings"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

func CreateAuthMenuAssignFactory(sqlType string) *AuthMenuAssignModel {
	return &AuthMenuAssignModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

type AuthMenuAssignModel struct {
	model.BaseModel
}

// GetSystemMenuButtonList 待分配的系统菜单、按钮 数据列表
// 注意：按钮的id有可能和主菜单id重复，所以按钮id基准值增加 100000 （10万），后续分配权限时减去 10万即可
func (a *AuthMenuAssignModel) GetSystemMenuButtonList() (counts int64, data []AuthSystemMenuButton) {
	sql := `
			SELECT @row_number:=@row_number+1 as  auto_key, a.id  AS  system_menu_button_id,a.fid  AS  system_menu_fid,a.title,
			'menu'  AS node_type,
			(CASE WHEN a.fid=0 THEN 1 ELSE 0 END)  AS  expand,
			a.sort
			FROM
			tb_auth_system_menu a  CROSS JOIN (SELECT @row_number:=0) AS t0
			UNION  
			SELECT 
			@row_number:=@row_number+1 as  auto_key, IFNULL( c.id,0)+? AS button_id,
			IFNULL( b.fr_auth_system_menu_id,0) AS fr_auth_system_menu_id,
			COALESCE(NULLIF(b.button_alias_name,''),IFNULL(c.cn_name,''))  AS button_name,
			'button' AS node_type,
			0  AS  expand,
			0 AS sort
			FROM
			tb_auth_system_menu_button  b   
			LEFT JOIN  tb_auth_button_cn_en  c  ON  b.fr_auth_button_cn_en_id=c.id
			ORDER   BY  sort  DESC,system_menu_fid ASC , system_menu_button_id ASC
			`
	if res := a.Raw(sql, TmpVal).Find(&data); res.Error == nil && res.RowsAffected > 0 {
		return res.RowsAffected, data
	} else {
		variable.ZapLog.Error("查询系统待分配菜单出错：", zap.Error(res.Error))
	}

	return 0, nil
}

// 已分配给部门、岗位的系统菜单、按钮
func (a *AuthMenuAssignModel) GetAssignedMenuButtonList(orgPostId int) (counts int64, data []AssignedSystemMenuButton) {
	sql := `
			SELECT  
			 @row_number:=@row_number+1 as auto_key,
			b.id AS  system_menu_button_id,b.fid AS system_menu_fid, b.title,
			'menu' AS node_type,
			(case  when b.fid=0 then 1 else 0  end) AS expand,
			a.fr_auth_orgnization_post_id  AS org_post_id,a.id  AS  auth_post_mount_has_menu_id, b.sort  AS  sort1,0 AS  sort2 
			FROM 
			tb_auth_post_mount_has_menu  a , tb_auth_system_menu  b  CROSS JOIN (SELECT @row_number:=0) AS t0
			WHERE  a.fr_auth_system_menu_id=b.id
			AND  a.status=1
			AND  a.fr_auth_orgnization_post_id=?
			UNION
			SELECT  
			@row_number:=@row_number+1 as auto_key,
			IFNULL(c.id,0)   AS  post_mount_has_menu_button_id,
			a.fr_auth_system_menu_id,
			COALESCE(NULLIF(c.button_alias_name,''),IFNULL(d.cn_name,'') ) AS button_name,
			'button' AS node_type,
			0 AS expand, a.fr_auth_orgnization_post_id  AS org_post_id,
			a.id  AS  auth_post_mount_has_menu_id  ,0 AS  sort1,  d.id  AS sort2
			FROM 
			tb_auth_post_mount_has_menu  a ,tb_auth_post_mount_has_menu_button  c  ,tb_auth_button_cn_en  d
			WHERE
			a.id=c.fr_auth_post_mount_has_menu_id
			AND
			c.fr_auth_button_cn_en_id=d.id
			AND   a.status=1
			AND a.fr_auth_orgnization_post_id=?
			ORDER   BY   sort1  DESC, sort2 ASC, system_menu_button_id  ASC ,system_menu_fid  ASC
			`
	if res := a.Raw(sql, orgPostId, orgPostId).Find(&data); res.Error == nil && res.RowsAffected > 0 {
		return res.RowsAffected, data
	}
	return 0, nil
}

// 根据用户id查询已经分配的菜单
func (a *AuthMenuAssignModel) GetAuthByUserId(userId int) (OrgTree []OrgTree) {
	sql := `
		SELECT GROUP_CONCAT(b.path_info) id
		FROM
		tb_auth_post_members a
		LEFT JOIN tb_auth_organization_post b
		ON a.fr_auth_organization_post_id = b.id
		WHERE a.status=1 AND a.fr_user_id = ?
		GROUP BY a.fr_user_id
	`
	var orgPathInfo string
	if res := a.Raw(sql, userId).First(&orgPathInfo); res.Error != nil {
		variable.ZapLog.Error("查询用户所在的岗位、部门、公司节点出错：" + res.Error.Error())
		return nil
	} else if len(orgPathInfo) == 0 {
		return nil
	}
	sql = `
		SELECT   
			c.id,c.fid AS org_fid,
			c.title AS  org_title,  'dept' AS   node_type,
			1 AS expand
			FROM tb_auth_organization_post c
			WHERE FIND_IN_SET(c.id,? ) AND c.status=1
			UNION  
			SELECT DISTINCT  
			d.id *100, 
			-- e.id  as   menu_id,
			(CASE WHEN e.fid=0 THEN d.fr_auth_orgnization_post_id  ELSE  
			(SELECT  id*100  FROM  tb_auth_post_mount_has_menu  WHERE  fr_auth_orgnization_post_id=d.fr_auth_orgnization_post_id  AND  fr_auth_system_menu_id=e.fid  LIMIT 1 ) 
			END)  AS   fid ,
			e.title ,
			'menu' AS   node_type,
			(CASE WHEN  e.fid =0  THEN 1  ELSE   0 END) AS expand
			FROM  tb_auth_post_mount_has_menu  d ,tb_auth_system_menu  e 
			WHERE  
			FIND_IN_SET(d.fr_auth_orgnization_post_id,?)
			AND
			d.fr_auth_system_menu_id=e.id 
			UNION
			SELECT
			9000000+f.id AS  button_id ,
			f.fr_auth_post_mount_has_menu_id*100 AS  fid ,
			g.cn_name AS  button_name,
			'button' AS  node_type,
			0 AS expand
			FROM  
			tb_auth_post_mount_has_menu_button f  ,
			tb_auth_post_mount_has_menu d ,
			tb_auth_button_cn_en  g
			WHERE  f.fr_auth_post_mount_has_menu_id=d.id
			AND  d.status=1 AND f.status=1 AND 
			g.id=f.fr_auth_button_cn_en_id
			AND  FIND_IN_SET(d.fr_auth_orgnization_post_id,?)
			`
	a.Raw(sql, orgPathInfo, orgPathInfo, orgPathInfo).Scan(&OrgTree)
	return
}

// ---------------------------------------------------------------------------
// 20261030 批量分配权限相关代码升级、优化
// 以下为批量分配、批量删除的 sql 原语，由 app/service/auth_menu_assign 服务统筹调用。
// 所有批量写入均使用 INSERT IGNORE，依赖表上已有的唯一索引保证幂等：
//   tb_auth_post_mount_has_menu          idx_post_menu(fr_auth_orgnization_post_id, fr_auth_system_menu_id)
//   tb_auth_post_mount_has_menu_button   idx_menu_button(fr_auth_post_mount_has_menu_id, fr_auth_button_cn_en_id)
//   tb_auth_casbin_rule                  idx_vp01(ptype, v0, v1, v2)
// 写之前统一按唯一键升序排序，保证并发场景下的加锁顺序一致。
// ---------------------------------------------------------------------------

// GetMenuPathRows 查询菜单的层级路径，用于一次性展开所有父级菜单
func (a *AuthMenuAssignModel) GetMenuPathRows(db *gorm.DB, menuIds []int) (rows []MenuPathRow, err error) {
	if len(menuIds) == 0 {
		return nil, nil
	}
	sql := "SELECT id,fid,COALESCE(path_info,'') AS path_info FROM tb_auth_system_menu WHERE id IN (?)"
	err = db.Raw(sql, menuIds).Scan(&rows).Error
	return
}

// BatchInsertOrgMenus 批量写入组织机构与菜单的挂接关系
func (a *AuthMenuAssignModel) BatchInsertOrgMenus(db *gorm.DB, rows []OrgMenuRow) error {
	if len(rows) == 0 {
		return nil
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].OrgId == rows[j].OrgId {
			return rows[i].MenuId < rows[j].MenuId
		}
		return rows[i].OrgId < rows[j].OrgId
	})
	values := make([][]interface{}, 0, len(rows))
	for _, row := range rows {
		values = append(values, []interface{}{row.OrgId, row.MenuId, 1})
	}
	return execBatchInsert(db, "tb_auth_post_mount_has_menu",
		[]string{"fr_auth_orgnization_post_id", "fr_auth_system_menu_id", "status"}, values)
}

// GetOrgMenuIdMap 批量查询组织机构已挂接的菜单 id，返回 orgId -> menuId -> 挂接id
func (a *AuthMenuAssignModel) GetOrgMenuIdMap(db *gorm.DB, orgIds, menuIds []int) (map[int]map[int]int, error) {
	ret := make(map[int]map[int]int)
	if len(orgIds) == 0 || len(menuIds) == 0 {
		return ret, nil
	}
	var rows []MountMenuRow
	sql := `SELECT id,fr_auth_orgnization_post_id,fr_auth_system_menu_id
			FROM tb_auth_post_mount_has_menu
			WHERE fr_auth_orgnization_post_id IN (?) AND fr_auth_system_menu_id IN (?) AND status=1`
	if err := db.Raw(sql, orgIds, menuIds).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		if ret[row.FrAuthOrgnizationPostId] == nil {
			ret[row.FrAuthOrgnizationPostId] = make(map[int]int)
		}
		ret[row.FrAuthOrgnizationPostId][row.FrAuthSystemMenuId] = row.Id
	}
	return ret, nil
}

// BatchInsertMountButtons 批量写入组织菜单下的按钮权限
func (a *AuthMenuAssignModel) BatchInsertMountButtons(db *gorm.DB, rows []MountButtonRow) error {
	if len(rows) == 0 {
		return nil
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].MountMenuId == rows[j].MountMenuId {
			return rows[i].ButtonId < rows[j].ButtonId
		}
		return rows[i].MountMenuId < rows[j].MountMenuId
	})
	values := make([][]interface{}, 0, len(rows))
	for _, row := range rows {
		values = append(values, []interface{}{row.MountMenuId, row.ButtonId, row.Alias, 1})
	}
	return execBatchInsert(db, "tb_auth_post_mount_has_menu_button",
		[]string{"fr_auth_post_mount_has_menu_id", "fr_auth_button_cn_en_id", "button_alias_name", "status"}, values)
}

// GetMountButtonIdMap 批量查询已写入的按钮挂接 id
func (a *AuthMenuAssignModel) GetMountButtonIdMap(db *gorm.DB, mountMenuIds, buttonIds []int) (map[MountButtonKey]int, error) {
	ret := make(map[MountButtonKey]int)
	if len(mountMenuIds) == 0 || len(buttonIds) == 0 {
		return ret, nil
	}
	var rows []MountButtonRowQuery
	sql := `SELECT id,fr_auth_post_mount_has_menu_id,fr_auth_button_cn_en_id
			FROM tb_auth_post_mount_has_menu_button
			WHERE fr_auth_post_mount_has_menu_id IN (?) AND fr_auth_button_cn_en_id IN (?) AND status=1`
	if err := db.Raw(sql, mountMenuIds, buttonIds).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		ret[MountButtonKey{MountMenuId: row.FrAuthPostMountHasMenuId, ButtonId: row.FrAuthButtonCnEnId}] = row.Id
	}
	return ret, nil
}

// GetButtonApiRows 批量查询按钮对应的接口信息
func (a *AuthMenuAssignModel) GetButtonApiRows(db *gorm.DB, menuIds, buttonIds []int) ([]ButtonApiRow, error) {
	if len(menuIds) == 0 || len(buttonIds) == 0 {
		return nil, nil
	}
	var rows []ButtonApiRow
	sql := `SELECT fr_auth_system_menu_id,fr_auth_button_cn_en_id,
			COALESCE(request_url,'') AS request_url,
			COALESCE(UPPER(request_method),'') AS request_method
			FROM tb_auth_system_menu_button
			WHERE fr_auth_system_menu_id IN (?) AND fr_auth_button_cn_en_id IN (?)`
	err := db.Raw(sql, menuIds, buttonIds).Scan(&rows).Error
	return rows, err
}

// BatchInsertCasbinPolicies 批量写入 casbin 的 p 策略
func (a *AuthMenuAssignModel) BatchInsertCasbinPolicies(db *gorm.DB, rows []CasbinPolicyRow) error {
	if len(rows) == 0 {
		return nil
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].OrgId != rows[j].OrgId {
			return rows[i].OrgId < rows[j].OrgId
		}
		if rows[i].Url != rows[j].Url {
			return rows[i].Url < rows[j].Url
		}
		if rows[i].Method != rows[j].Method {
			return rows[i].Method < rows[j].Method
		}
		return rows[i].ButtonId < rows[j].ButtonId
	})
	values := make([][]interface{}, 0, len(rows))
	for _, row := range rows {
		values = append(values, []interface{}{"p", row.OrgId, row.Url, row.Method, row.ButtonId, "", "", ""})
	}
	return execBatchInsert(db, "tb_auth_casbin_rule",
		[]string{"ptype", "v0", "v1", "v2", "fr_auth_post_mount_has_menu_button_id", "v3", "v4", "v5"}, values)
}

// GetOrgPathRows 批量查询组织机构的层级路径
func (a *AuthMenuAssignModel) GetOrgPathRows(db *gorm.DB, orgIds []int) (rows []OrgPathRow, err error) {
	if len(orgIds) == 0 {
		return nil, nil
	}
	sql := "SELECT id,COALESCE(path_info,'') AS path_info FROM tb_auth_organization_post WHERE id IN (?)"
	err = db.Raw(sql, orgIds).Scan(&rows).Error
	return
}

// BatchInsertCasbinGroups 批量写入 casbin 的 g 角色继承关系
func (a *AuthMenuAssignModel) BatchInsertCasbinGroups(db *gorm.DB, rows []CasbinGroupRow) error {
	if len(rows) == 0 {
		return nil
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].ChildId == rows[j].ChildId {
			return rows[i].ParentId < rows[j].ParentId
		}
		return rows[i].ChildId < rows[j].ChildId
	})
	values := make([][]interface{}, 0, len(rows))
	for _, row := range rows {
		values = append(values, []interface{}{"g", row.ChildId, row.ParentId, "", "", "", ""})
	}
	return execBatchInsert(db, "tb_auth_casbin_rule",
		[]string{"ptype", "v0", "v1", "v2", "v3", "v4", "v5"}, values)
}

// GetMountButtonIdsByMountMenuId 查询某个已分配菜单下的全部按钮挂接id
func (a *AuthMenuAssignModel) GetMountButtonIdsByMountMenuId(db *gorm.DB, mountMenuId int) (ids []int, err error) {
	sql := "SELECT id FROM tb_auth_post_mount_has_menu_button WHERE fr_auth_post_mount_has_menu_id=?"
	err = db.Raw(sql, mountMenuId).Scan(&ids).Error
	return
}

// DeleteCasbinRulesByButtonIds 批量删除按钮对应的 casbin p 策略
func (a *AuthMenuAssignModel) DeleteCasbinRulesByButtonIds(db *gorm.DB, buttonIds []int) error {
	for start := 0; start < len(buttonIds); start += batchDeleteChunkSize {
		end := start + batchDeleteChunkSize
		if end > len(buttonIds) {
			end = len(buttonIds)
		}
		sql := "DELETE FROM tb_auth_casbin_rule WHERE fr_auth_post_mount_has_menu_button_id IN (?) AND ptype='p'"
		if err := db.Exec(sql, buttonIds[start:end]).Error; err != nil {
			return err
		}
	}
	return nil
}

// DeleteMountButtonsByMountMenuId 删除某个已分配菜单下的全部按钮挂接数据
func (a *AuthMenuAssignModel) DeleteMountButtonsByMountMenuId(db *gorm.DB, mountMenuId int) error {
	sql := "DELETE FROM tb_auth_post_mount_has_menu_button WHERE fr_auth_post_mount_has_menu_id=?"
	return db.Exec(sql, mountMenuId).Error
}

// DeleteMountMenu 删除组织机构的菜单挂接数据
func (a *AuthMenuAssignModel) DeleteMountMenu(db *gorm.DB, mountMenuId int) error {
	sql := "DELETE FROM tb_auth_post_mount_has_menu WHERE id=?"
	return db.Exec(sql, mountMenuId).Error
}

// DeleteMountButton 删除组织机构的按钮挂接数据
func (a *AuthMenuAssignModel) DeleteMountButton(db *gorm.DB, mountButtonId int) error {
	sql := "DELETE FROM tb_auth_post_mount_has_menu_button WHERE id=?"
	return db.Exec(sql, mountButtonId).Error
}

// execBatchInsert 按固定行数分块执行批量 INSERT IGNORE
func execBatchInsert(db *gorm.DB, table string, columns []string, values [][]interface{}) error {
	for start := 0; start < len(values); start += batchInsertChunkSize {
		end := start + batchInsertChunkSize
		if end > len(values) {
			end = len(values)
		}
		sql, args := buildBatchInsertSQL(table, columns, values[start:end])
		if err := db.Exec(sql, args...).Error; err != nil {
			return err
		}
	}
	return nil
}

// buildBatchInsertSQL 拼装多值 INSERT IGNORE 语句
func buildBatchInsertSQL(table string, columns []string, values [][]interface{}) (string, []interface{}) {
	rowPlaceholder := "(" + strings.TrimRight(strings.Repeat("?,", len(columns)), ",") + ")"
	var builder strings.Builder
	builder.WriteString("INSERT IGNORE INTO ")
	builder.WriteString(table)
	builder.WriteString("(")
	builder.WriteString(strings.Join(columns, ","))
	builder.WriteString(") VALUES ")
	args := make([]interface{}, 0, len(values)*len(columns))
	for i, row := range values {
		if i > 0 {
			builder.WriteString(",")
		}
		builder.WriteString(rowPlaceholder)
		args = append(args, row...)
	}
	return builder.String(), args
}
