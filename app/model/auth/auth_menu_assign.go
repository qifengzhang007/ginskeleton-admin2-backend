package auth

import (
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"ginskeleton/app/global/variable"
	"ginskeleton/app/model"

	"github.com/go-sql-driver/mysql"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	// authAssignMaxRetryTimes 权限分配写操作遇见死锁、锁等待超时时的最大重试次数
	authAssignMaxRetryTimes = 5
	// mysql 错误码：死锁、锁等待超时
	mysqlErrNoDeadlock       = 1213
	mysqlErrNoLockWaitTimout = 1205
)

// isLockConflictError 判断错误是否为 MySQL 死锁(1213)或锁等待超时(1205)，只有这类错误才值得重试
func isLockConflictError(err error) bool {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		return mysqlErr.Number == mysqlErrNoDeadlock || mysqlErr.Number == mysqlErrNoLockWaitTimout
	}
	return false
}

// execWithLockRetry 执行 fn，仅在遇见死锁/锁等待超时时按递增退避+随机抖动重试，其余错误直接返回
func execWithLockRetry(fn func() error) error {
	var err error
	for attempt := 0; attempt < authAssignMaxRetryTimes; attempt++ {
		if err = fn(); err == nil {
			return nil
		}
		if !isLockConflictError(err) {
			return err
		}
		variable.ZapLog.Warn("权限分配遇见死锁/锁等待超时，准备重试", zap.Int("retry_times", attempt+1), zap.Error(err))
		time.Sleep(time.Duration(20*(attempt+1))*time.Millisecond + time.Duration(rand.Intn(30))*time.Millisecond)
	}
	return err
}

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

// 给组织机构（部门、岗位）分配菜单权限
// 并发死锁防护说明：
//  1. 原实现使用 INSERT ... SELECT ... WHERE NOT EXISTS(... FOR UPDATE)，并发场景下会对唯一索引间隙加 next-key 锁，
//     前端批量勾选并发提交时，多个事务相互持有间隙锁并等待对方的插入意向锁，极易产生死锁；
//  2. 重写后统一使用 INSERT IGNORE（依赖表上已有的唯一索引 idx_post_menu / idx_menu_button / idx_vp01 去重），
//     不再对不存在的记录加间隙锁，从源头避免此类死锁；
//  3. 单个节点的多步写入（菜单/按钮/casbin策略/角色继承关系）放在同一个短事务中执行，保证原子性；
//  4. 极端情况下仍发生死锁时（InnoDB 会自动回滚其中一个事务），整个事务按错误类型精确重试，重试均为幂等操作。
func (a *AuthMenuAssignModel) AssginAuthForOrg(orgId, systemMenuButtonId, systemMenuFid int, nodeType, title string) (assignRes bool) {
	err := execWithLockRetry(func() error {
		return a.Transaction(func(tx *gorm.DB) error {
			txAssign := &AuthMenuAssignModel{BaseModel: model.BaseModel{DB: tx}}
			return txAssign.assignAuthForOrg(orgId, systemMenuButtonId, systemMenuFid, nodeType, title)
		})
	})
	if err != nil {
		variable.ZapLog.Error("AssginAuthForOrg 分配权限失败",
			zap.Int("orgId", orgId), zap.Int("systemMenuButtonId", systemMenuButtonId),
			zap.String("nodeType", nodeType), zap.Error(err))
		return false
	}
	return true
}

// assignAuthForOrg 权限分配核心逻辑，在事务内执行，通过 error 上报失败以便整体回滚、重试
func (a *AuthMenuAssignModel) assignAuthForOrg(orgId, systemMenuButtonId, systemMenuFid int, nodeType, title string) error {
	// 1.菜单分配权限：当前菜单以及向上最多2级父级菜单（共3级），依赖唯一索引 idx_post_menu 去重
	if nodeType == "menu" {
		sqlMenu := `INSERT  IGNORE  INTO tb_auth_post_mount_has_menu(fr_auth_orgnization_post_id,fr_auth_system_menu_id) VALUES(?,?)`
		menuId := systemMenuButtonId
		for level := 0; level < 3 && menuId > 0; level++ {
			if res := a.Exec(sqlMenu, orgId, menuId); res.Error != nil {
				return fmt.Errorf("tb_auth_post_mount_has_menu 插入菜单(id=%d)出错: %w", menuId, res.Error)
			}
			var fid int
			if err := a.Raw("SELECT fid FROM tb_auth_system_menu WHERE id=? LIMIT 1", menuId).Row().Scan(&fid); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					break
				}
				return fmt.Errorf("查询菜单(id=%d)父级出错: %w", menuId, err)
			}
			menuId = fid
		}
		return nil
	}

	// 2.按钮权限分配
	if nodeType == "button" {
		var buttonId = systemMenuButtonId - TmpVal //  button_id 还原为真实id
		var postMountHasMenuId int
		if err := a.Raw("SELECT id FROM tb_auth_post_mount_has_menu WHERE fr_auth_orgnization_post_id=? AND fr_auth_system_menu_id=? AND status=1 LIMIT 1", orgId, systemMenuFid).Row().Scan(&postMountHasMenuId); err != nil {
			return fmt.Errorf("tb_auth_post_mount_has_menu 查询(orgId=%d,menuId=%d)出错: %w", orgId, systemMenuFid, err)
		}
		if buttonId > 0 {
			// 依赖唯一索引 idx_menu_button 去重
			sqlButton := `INSERT  IGNORE  INTO tb_auth_post_mount_has_menu_button(fr_auth_post_mount_has_menu_id,fr_auth_button_cn_en_id,button_alias_name) VALUES(?,?,?)`
			if res := a.Exec(sqlButton, postMountHasMenuId, buttonId, title); res.Error != nil {
				return fmt.Errorf("tb_auth_post_mount_has_menu_button 插入按钮(id=%d)出错: %w", buttonId, res.Error)
			}
			// 3.继续分配接口的访问权限(casbin_rules写入相关数据)
			var lastID int
			if err := a.Raw("SELECT id FROM tb_auth_post_mount_has_menu_button WHERE fr_auth_post_mount_has_menu_id=? AND fr_auth_button_cn_en_id=? LIMIT 1", postMountHasMenuId, buttonId).Row().Scan(&lastID); err != nil {
				return fmt.Errorf("tb_auth_post_mount_has_menu_button 回查 id 出错: %w", err)
			}
			return a.assignCasbinAuthPolicyToOrg(lastID, nodeType)
		}
	}
	return nil
}

// 从组织机构（部门、岗位）删除权限
func (a *AuthMenuAssignModel) DeleteAuthFromOrg(postMountHasMenuId, postMountHasMenuButtonId int, nodeType string) bool {
	if nodeType == "menu" {
		sql := "DELETE   FROM tb_auth_post_mount_has_menu WHERE  id=?"
		if res := a.Exec(sql, postMountHasMenuId); res.Error == nil {
			return true
		}
	} else if nodeType == "button" {
		sql := "DELETE   FROM tb_auth_post_mount_has_menu_button WHERE  id=?"
		if res := a.Exec(sql, postMountHasMenuButtonId); res.Error == nil {

			return a.DeleteCasbibRules(postMountHasMenuButtonId, nodeType)
		}
	}
	return false
}

// 删除 casbin 表接口已分配的权限
func (a *AuthMenuAssignModel) DeleteCasbibRules(authPostMountHasMenuButtonId int, nodeType string) (resBool bool) {
	resBool = true
	if nodeType == "button" {
		sql := "DELETE FROM tb_auth_casbin_rule  WHERE fr_auth_post_mount_has_menu_button_id=? AND ptype='p' "
		if res := a.Exec(sql, authPostMountHasMenuButtonId); res.Error != nil {
			// 角色继承关系暂时不删除，只要删除相关的节点权限即可
			variable.ZapLog.Error("AuthMenuAssignModel 删除casbin权限失败" + res.Error.Error())
			resBool = false
		}
	}
	return
}

// 给组织机构节点分配casbin的policy策略权限
// 死锁防护说明参见 AssginAuthForOrg 函数头注释，本函数保留原有签名与语义，供外部独立调用
func (a *AuthMenuAssignModel) AssginCasbinAuthPolicyToOrg(authPostMountHasMenuButtonId int, nodeType string) (resBool bool) {
	err := execWithLockRetry(func() error {
		return a.Transaction(func(tx *gorm.DB) error {
			return (&AuthMenuAssignModel{BaseModel: model.BaseModel{DB: tx}}).assignCasbinAuthPolicyToOrg(authPostMountHasMenuButtonId, nodeType)
		})
	})
	if err != nil {
		variable.ZapLog.Error("AssginCasbinAuthPolicyToOrg 分配casbin策略权限失败", zap.Int("authPostMountHasMenuButtonId", authPostMountHasMenuButtonId), zap.Error(err))
		return false
	}
	return true
}

// assignCasbinAuthPolicyToOrg casbin policy 分配核心逻辑，在事务内执行，通过 error 上报失败以便整体回滚、重试
func (a *AuthMenuAssignModel) assignCasbinAuthPolicyToOrg(authPostMountHasMenuButtonId int, nodeType string) error {
	// 分配了按钮，才可以同步分配按钮对应的路由接口
	if nodeType != "button" {
		return nil
	}
	// 首先给组织机构分配p权限(policy权限)
	sql := `
		SELECT
		'p' as ptype,b.fr_auth_orgnization_post_id ,c.request_url,UPPER(c.request_method)  AS request_method ,
		a.id AS auth_post_mount_has_menu_button_id , b.id   AS   auth_post_mount_has_menu_id
		FROM  tb_auth_post_mount_has_menu_button  a ,tb_auth_post_mount_has_menu b   ,tb_auth_system_menu_button c
		WHERE   a.id=?  AND a.fr_auth_post_mount_has_menu_id = b.id
		AND  c.fr_auth_system_menu_id  = b.fr_auth_system_menu_id  AND  c.fr_auth_button_cn_en_id  =a.fr_auth_button_cn_en_id
		`
	var tmp struct {
		Ptype                        string
		FrAuthOrgnizationPostId      int
		RequestUrl                   string
		RequestMethod                string
		AuthPostMountHasMenuButtonId int
	}
	if res := a.Raw(sql, authPostMountHasMenuButtonId).First(&tmp); res.Error != nil || tmp.Ptype == "" {
		return fmt.Errorf("根据参数 authPostMountHasMenuButtonId=%d 查询按钮接口信息出错: %v", authPostMountHasMenuButtonId, res.Error)
	}
	// 依赖唯一索引 idx_vp01(ptype,v0,v1,v2) 去重
	sql = `INSERT  IGNORE  INTO tb_auth_casbin_rule(ptype,v0,v1,v2,fr_auth_post_mount_has_menu_button_id,v3,v4,v5) VALUES(?,?,?,?,?,'','','')`
	if res := a.Exec(sql, tmp.Ptype, tmp.FrAuthOrgnizationPostId, tmp.RequestUrl, tmp.RequestMethod, tmp.AuthPostMountHasMenuButtonId); res.Error != nil {
		return fmt.Errorf("tb_auth_casbin_rule 写入 p 策略出错: %w", res.Error)
	}
	// 为当前节点继续分配g(group权限，设置部门继承关系)
	return a.assignCasbinAuthGroupToOrg(tmp.FrAuthOrgnizationPostId)
}

// 给组织机构节点分配casbin的group（角色继承关系权限）
// 死锁防护说明参见 AssginAuthForOrg 函数头注释，本函数保留原有签名与语义，供外部独立调用
func (a *AuthMenuAssignModel) AssginCasbinAuthGroupToOrg(orgId int) (resBool bool) {
	err := execWithLockRetry(func() error {
		return a.Transaction(func(tx *gorm.DB) error {
			return (&AuthMenuAssignModel{BaseModel: model.BaseModel{DB: tx}}).assignCasbinAuthGroupToOrg(orgId)
		})
	})
	if err != nil {
		variable.ZapLog.Error("AssginCasbinAuthGroupToOrg 分配casbin角色继承关系失败", zap.Int("orgId", orgId), zap.Error(err))
		return false
	}
	return true
}

// assignCasbinAuthGroupToOrg casbin group 分配核心逻辑，在事务内执行，通过 error 上报失败以便整体回滚、重试
func (a *AuthMenuAssignModel) assignCasbinAuthGroupToOrg(orgId int) error {
	var pathInfo string
	if err := a.Raw("SELECT path_info FROM tb_auth_organization_post WHERE id=? LIMIT 1", orgId).Row().Scan(&pathInfo); err != nil {
		return fmt.Errorf("查询组织机构(id=%d) path_info 出错: %w", orgId, err)
	}
	if len(pathInfo) == 0 {
		return nil
	}
	orgIdArray := strings.Split(pathInfo, ",")
	orgLen := len(orgIdArray)
	// 依赖唯一索引 idx_vp01(ptype,v0,v1,v2) 去重
	sqlG := `INSERT  IGNORE  INTO tb_auth_casbin_rule (ptype,v0,v1,v2,v3,v4,v5) VALUES('g',?,?,'','','','')`
	var lastId = 0
	for i := 1; i <= orgLen; i++ {
		// 从叶子向根遍历组织机构id，i=1 为当前节点自身，跳过插入，仅建立 lastId(子级) -> id(父级) 的继承关系
		id, convErr := strconv.Atoi(orgIdArray[orgLen-i])
		if convErr != nil {
			variable.ZapLog.Warn("组织机构 path_info 片段解析失败，已跳过", zap.String("path_info", pathInfo), zap.String("fragment", orgIdArray[orgLen-i]))
			id = 0
		}
		if convErr == nil && i > 1 && id > 0 {
			if res := a.Exec(sqlG, lastId, id); res.Error != nil {
				return fmt.Errorf("tb_auth_casbin_rule 写入 g 继承关系(%d->%d)出错: %w", lastId, id, res.Error)
			}
		}
		lastId = id
	}
	return nil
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
