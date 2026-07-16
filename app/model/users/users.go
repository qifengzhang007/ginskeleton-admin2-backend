package users

import (
	"ginskeleton/app/global/variable"
	"ginskeleton/app/model"
	"ginskeleton/app/utils/data_bind"
	"ginskeleton/app/utils/md5_encrypt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 创建 userFactory
// 参数说明： 传递空值，默认使用 配置文件选项：UseDbType（mysql）
func CreateUserFactory(sqlType string) *UsersModel {
	return &UsersModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

type UsersModel struct {
	model.BaseModel
	UserName    string `gorm:"column:user_name" json:"user_name"`
	Pass        string `json:"pass"`
	Phone       string `json:"phone"`
	RealName    string `gorm:"column:real_name" json:"real_name"`
	Status      int    `json:"status"`
	Avatar      string `gorm:"column:avatar" json:"avatar"`
	LoginTimes  int    `json:"login_times"`
	Remark      string `json:"remark"`
	LastLoginIp string `gorm:"column:last_login_ip" json:"last_login_ip"`
}

// 表名
func (u *UsersModel) TableName() string {
	return "tb_users"
}

// 用户注册（写一个最简单的使用账号、密码注册即可）
func (u *UsersModel) Register(userName, pass, userIp string) bool {
	sql := "INSERT  INTO tb_users(user_name,pass,last_login_ip) SELECT ?,?,? FROM DUAL   WHERE NOT EXISTS (SELECT 1  FROM tb_users WHERE  user_name=?)"
	result := u.Exec(sql, userName, pass, userIp, userName)
	if result.RowsAffected > 0 {
		return true
	} else {
		return false
	}
}

// 用户登录,
func (u *UsersModel) Login(userName string, pass string) *UsersModel {
	sql := "select id, user_name,real_name,pass,phone  from tb_users where  user_name=?  limit 1"
	result := u.Raw(sql, userName).First(u)
	if result.Error == nil {
		// 账号密码验证成功
		if len(u.Pass) > 0 && (u.Pass == md5_encrypt.Base64Md5(pass)) {
			//同时将用户表登陆次数 ++
			sql = "UPDATE  tb_users  set login_times=login_times+1  where  id=?"
			if result = u.Exec(sql, u.Id); result.Error == nil {
				return u
			} else {
				variable.ZapLog.Error("用户登录次数++出错:", zap.Error(result.Error))
			}
		}
	} else {
		variable.ZapLog.Error("根据账号查询单条记录出错:", zap.Error(result.Error))
	}
	return nil
}

// 记录用户登陆（login）生成的token，每次登陆记录一次token
func (u *UsersModel) OauthLoginToken(userId int64, token string, expiresAt int64, clientIp string) bool {
	sql := `
		INSERT   INTO  tb_auth_access_tokens(fr_user_id,action_name,token,expires_at,client_ip) 
		SELECT  ?,'login',? ,?,? FROM DUAL    WHERE   NOT   EXISTS(SELECT  1  FROM  tb_auth_access_tokens a WHERE  a.fr_user_id=?  AND a.action_name='login' AND a.token=?  )
	`
	//注意：token的精确度为秒，如果在一秒之内，一个账号多次调用接口生成的token其实是相同的，这样写入数据库，第二次的影响行数为0，知己实际上操作仍然是有效的。
	//所以这里的判断影响行数>=0 都是正确的，只有 -1 才是执行失败、错误
	if u.Exec(sql, userId, token, time.Unix(expiresAt, 0).Format(variable.DateFormat), clientIp, userId, token).Error == nil {
		// 异步缓存用户有效的token到redis
		if variable.ConfigYml.GetInt("Token.IsCacheToRedis") == 1 {
			go u.ValidTokenCacheToRedis(userId)
		}
		return true
	}
	return false
}

// 用户刷新token,条件检查: 相关token在过期的时间之内，就符合刷新条件
func (u *UsersModel) OauthRefreshConditionCheck(userId int64, oldToken string) bool {
	// 首先判断旧token在本系统自带的数据库已经存在，才允许继续执行刷新逻辑
	var oldTokenIsExists int
	sql := "SELECT count(*)  as  counts FROM tb_auth_access_tokens  WHERE fr_user_id =? and token=? and NOW()<DATE_ADD(expires_at,INTERVAL  ? SECOND)"
	if u.Raw(sql, userId, oldToken, variable.ConfigYml.GetInt64("Token.JwtTokenRefreshAllowSec")).First(&oldTokenIsExists).Error == nil && oldTokenIsExists == 1 {
		return true
	}
	return false
}

// 用户刷新token
func (u *UsersModel) OauthRefreshToken(userId, expiresAt int64, oldToken, newToken, clientIp string) bool {
	sql := "UPDATE   tb_auth_access_tokens   SET  token=? ,expires_at=?,client_ip=?,updated_at=NOW(),action_name='refresh'  WHERE   fr_user_id=? AND token=?"
	if u.Exec(sql, newToken, time.Unix(expiresAt, 0).Format(variable.DateFormat), clientIp, userId, oldToken).Error == nil {
		// 异步缓存用户有效的token到redis
		if variable.ConfigYml.GetInt("Token.IsCacheToRedis") == 1 {
			go u.ValidTokenCacheToRedis(userId)
		}
		return true
	}
	return false
}

// 当用户更改密码后，所有的token都失效，必须重新登录
func (u *UsersModel) OauthResetToken(userId int64, newPass, clientIp string) bool {
	//如果用户新旧密码一致，直接返回true，不需要处理
	userItem, err := u.ShowOneItem(userId)
	if userItem != nil && err == nil && userItem.Pass == newPass {
		return true
	} else if userItem != nil {
		maxOnlineUsers := variable.ConfigYml.GetInt("Token.JwtTokenOnlineUsers")
		sql := "UPDATE  tb_auth_access_tokens  SET  revoked=1,updated_at=NOW(),action_name='ResetPass',client_ip=?  WHERE  fr_user_id=? AND revoked=0 ORDER BY id DESC LIMIT ?  "
		if u.Exec(sql, clientIp, userId, maxOnlineUsers).Error == nil {
			return true
		}
	}
	return false
}

// 当tb_users 删除数据，相关的token同步删除
func (u *UsersModel) OauthDestroyToken(userId int) bool {
	//如果用户新旧密码一致，直接返回true，不需要处理
	sql := "DELETE FROM  tb_auth_access_tokens WHERE  fr_user_id=?  "
	//判断>=0, 有些没有登录过的用户没有相关token，此语句执行影响行数为0，但是仍然是执行成功
	if u.Exec(sql, userId).Error == nil {
		return true
	}
	return false
}

// 判断用户token是否在数据库存在+状态OK
func (u *UsersModel) OauthCheckTokenIsOk(userId int64, token string) bool {
	sql := "SELECT   token  FROM  `tb_auth_access_tokens`  WHERE   fr_user_id=?  AND  revoked=0  AND  expires_at>NOW() ORDER  BY  expires_at  DESC , updated_at  DESC  LIMIT ?"
	maxOnlineUsers := variable.ConfigYml.GetInt("Token.JwtTokenOnlineUsers")
	rows, err := u.Raw(sql, userId, maxOnlineUsers).Rows()
	defer func() {
		//  凡是查询类记得释放记录集
		_ = rows.Close()
	}()
	if err == nil && rows != nil {
		for rows.Next() {
			var tempToken string
			err := rows.Scan(&tempToken)
			if err == nil {
				if tempToken == token {
					return true
				}
			}
		}
	}
	return false
}

// 禁用一个用户的: 1.tb_users表的 status 设置为 0，tb_auth_access_tokens 表的所有token删除
// 禁用一个用户的token请求（本质上就是把tb_users表的 status 字段设置为 0 即可）
func (u *UsersModel) SetTokenInvalid(userId int) bool {
	sql := "delete from  `tb_auth_access_tokens`  where  `fr_user_id`=?  "
	if u.Exec(sql, userId).Error == nil {
		if u.Exec("update  tb_users  set  status=0 where   id=?", userId).Error == nil {
			return true
		}
	}
	return false
}

// 根据用户ID查询一条信息
func (u *UsersModel) ShowOneItem(userId int64) (*UsersModel, error) {
	sql := "SELECT  a.id, a.user_name,a.real_name, a.login_times,a.phone, a.avatar,a.status,a.login_times,a.remark,a.created_at,a.updated_at FROM  tb_users  a  WHERE a.status=1 and   a.id=? LIMIT 1"
	result := u.Raw(sql, userId).First(u)
	if result.Error == nil {
		return u, nil
	} else {
		return nil, result.Error
	}
}

// 根据关键词查询用户表的条数
func (u *UsersModel) getPostListCounts(nameKeyWords, orgPostName string) (counts int64) {
	sql := `
			SELECT  COUNT(*)  AS   counts  FROM tb_users  a 
			LEFT  JOIN  tb_auth_post_members  b  ON  a.id=b.fr_user_id
			LEFT  JOIN  tb_auth_organization_post  c  ON b.fr_auth_organization_post_id=c.id
			WHERE  ( a.real_name  LIKE  ? or a.user_name  like ?)   AND   IFNULL( c.title,'')   LIKE  ?
		`
	if _ = u.Raw(sql, "%"+nameKeyWords+"%", "%"+nameKeyWords+"%", "%"+orgPostName+"%").First(&counts); counts > 0 {
		return counts
	} else {
		return 0
	}
}

// 查询（根据关键词模糊查询）
func (u *UsersModel) PostList(nameKeyWords, orgPostName string, limitStart, limitItems int) (totalCounts int64, temp []OrgPostList) {
	totalCounts = u.getPostListCounts(nameKeyWords, orgPostName)
	if totalCounts > 0 {
		sql := `
			SELECT  a.id, a.user_name, a.real_name,a.phone, a.status,a.last_login_ip,a.remark,a.login_times,created_at,updated_at,
			c.id AS org_post_id, c.title AS  org_post_name FROM tb_users  a 
			LEFT  JOIN  tb_auth_post_members  b  ON  a.id=b.fr_user_id
			LEFT  JOIN  tb_auth_organization_post  c  ON b.fr_auth_organization_post_id=c.id
			WHERE ( a.real_name  LIKE  ? or a.user_name  like ?)  AND   IFNULL( c.title,'')   LIKE  ?  limit  ?,?
			`
		if res := u.Raw(sql, "%"+nameKeyWords+"%", "%"+nameKeyWords+"%", "%"+orgPostName+"%", limitStart, limitItems).Find(&temp); res.RowsAffected > 0 {
			return totalCounts, temp
		} else {
			return totalCounts, nil
		}
	}
	return 0, nil
}

// 根据关键词查询用户表的条数
func (u *UsersModel) getCounts(userName string) (counts int64) {
	sql := "select  count(*) as counts from tb_users WHERE  ( user_name like ? or real_name like  ?) "
	if _ = u.Raw(sql, "%"+userName+"%", "%"+userName+"%").First(&counts); counts > 0 {
		return counts
	} else {
		return 0
	}
}

// 查询（根据关键词模糊查询）
func (u *UsersModel) List(userName string, limitStart, limitItems int) (totalCounts int64, list []UsersModel) {
	totalCounts = u.getCounts(userName)
	if totalCounts > 0 {
		sql := `
			SELECT  a.id, a.user_name, a.real_name,a.avatar, a.phone, a.status,a.last_login_ip,a.remark,a.login_times,
			created_at,updated_at  
			FROM  tb_users a WHERE  ( user_name LIKE ? OR real_name LIKE  ?) LIMIT ?,?
			`
		if res := u.Raw(sql, "%"+userName+"%", "%"+userName+"%", limitStart, limitItems).Find(&list); res.RowsAffected > 0 {
			return totalCounts, list
		} else {
			return totalCounts, nil
		}
	}
	return 0, nil
}

// 新增
func (u *UsersModel) InsertData(c *gin.Context) bool {
	var tmp UsersModel
	if err := data_bind.ShouldBindFormDataToModel(c, &tmp); err == nil {
		tmp.Pass = md5_encrypt.Base64Md5(tmp.Pass)
		tmp.LastLoginIp = c.ClientIP()
		// 用户名不能重复
		var counts int64
		u.Model(u).Where("user_name=?", tmp.UserName).Count(&counts)
		if counts == 0 {
			if res := u.Create(&tmp); res.Error == nil {
				return true
			} else {
				variable.ZapLog.Error("UsersModel 数据新增出错", zap.Error(res.Error))
			}
		} else {
			variable.ZapLog.Info("UsersModel 数据新增失败，用户名已经存在：" + tmp.UserName)
		}

	} else {
		variable.ZapLog.Error("UsersModel 数据绑定出错", zap.Error(err))
	}
	return false
}

// UpdateDataCheckUserNameIsUsed 更新前检查新的用户名是否已经存在（避免和别的账号重名）
func (u *UsersModel) UpdateDataCheckUserNameIsUsed(userId int, userName string) (exists int64) {
	sql := "select count(*) as counts from tb_users where  id!=?  AND user_name=?"
	_ = u.Raw(sql, userId, userName).First(&exists)
	return exists
}

// 更新
func (u *UsersModel) UpdateData(c *gin.Context) bool {
	var tmp UsersModel
	if err := data_bind.ShouldBindFormDataToModel(c, &tmp); err == nil {
		if strings.Trim(tmp.Pass, " ") == "####*****####" {
			// 系统默认虚拟密码，不对真实业务做任何处理
			tmp.Pass = ""
		} else {
			//fmt.Printf("修改密码收集到的上下文参数：%#+v\n", tmp)
			tmp.Pass = md5_encrypt.Base64Md5(tmp.Pass)
			tmp.LastLoginIp = c.ClientIP()
			//fmt.Printf("密码加密后的tmp：%#+v\n", tmp)
			// 如果用户密码被修改，那么redis中的token值也清除
			if variable.ConfigYml.GetInt("Token.IsCacheToRedis") == 1 {
				go u.DelTokenCacheFromRedis(tmp.Id)
			}
		}
		// updates 不会处理零值字段，save 会全量覆盖式更新字段
		// omit 忽略指定字段
		if len(tmp.Pass) > 0 {
			if u.OauthResetToken(tmp.Id, tmp.Pass, tmp.LastLoginIp) {
				if res := u.Debug().Omit("CreatedAt").Save(&tmp); res.Error == nil {
					return true
				} else {
					variable.ZapLog.Error("UsersModel 数据更更新出错", zap.Error(res.Error))
				}
			}
		} else {
			if res := u.Omit("CreatedAt", "Pass").Save(&tmp); res.Error == nil {
				return true
			} else {
				variable.ZapLog.Error("UsersModel 数据更更新出错", zap.Error(res.Error))
			}
		}
	}
	return false
}

// 删除用户以及关联的token记录
func (u *UsersModel) DeleteData(id int) bool {
	if id == 1 {
		// id 为 1 等于 admin 用户, 不能删除
		return false
	}
	// 删除用户时，清除用户缓存在redis的全部token
	if variable.ConfigYml.GetInt("Token.IsCacheToRedis") == 1 {
		go u.DelTokenCacheFromRedis(int64(id))
	}

	if u.Delete(u, id).Error == nil {
		if u.OauthDestroyToken(id) {
			go u.deleteDataHook(id)
			return true
		}
	}
	return false
}

// 删除用户后删除该用户的岗位挂接关系
func (u *UsersModel) deleteDataHook(id int) {
	sql := "DELETE   FROM  tb_auth_post_members WHERE fr_user_id=?"
	if res := u.Exec(sql, id); res.Error != nil {
		variable.ZapLog.Error("删除与用户相关的岗位成员表数据出错", zap.Error(res.Error))
	}
}

// 权限分配查询（包含用户岗位信息）
func (u *UsersModel) ListWithPost(userName string, limitStart, limitItems int) (totalCounts int64, list []AnalysisiUserList) {
	totalCounts = u.getCounts(userName)
	if totalCounts > 0 {
		sql := `
		SELECT  a.id, a.user_name, a.real_name, 
		(SELECT  
		REPLACE(IFNULL(GROUP_CONCAT(title ORDER   BY  id  ASC),''),',',' | ')
		FROM tb_auth_organization_post  b   WHERE   b.id  IN (
		SELECT  fr_auth_organization_post_id c FROM tb_auth_post_members  c WHERE   c.fr_user_id=a.id  AND   STATUS=1
		))   post_name 
		FROM  tb_users a WHERE  ( user_name LIKE ? OR real_name LIKE  ?) LIMIT ?,?
			`
		if res := u.Raw(sql, "%"+userName+"%", "%"+userName+"%", limitStart, limitItems).Find(&list); res.RowsAffected > 0 {
			return totalCounts, list
		} else {
			return totalCounts, nil
		}
	}
	return 0, nil
}

// 查询用户在指定页面拥有的按钮列表
func (u *UsersModel) GetButtonListByMenuId(orgIds []int, MenuId int64) (r []UserHasButtons) {
	sql := `
		SELECT  
		c.id ,c.cn_name,en_name
		FROM  
		tb_auth_post_mount_has_menu  a ,
		tb_auth_post_mount_has_menu_button b ,
		tb_auth_button_cn_en  c 
		WHERE
		a.id =b.fr_auth_post_mount_has_menu_id   
		AND
		b.fr_auth_button_cn_en_id=c.id
		AND 
		a.fr_auth_orgnization_post_id  IN  (?)
		AND
		a.fr_auth_system_menu_id  IN (?)
		`
	if res := u.Raw(sql, orgIds, MenuId).Find(&r); res.Error != nil {
		variable.ZapLog.Error("获取指定页面(菜单)所拥有的按钮权限出错", zap.Error(res.Error))
	}
	return
}

// 根据用户id查询是否为系统级管理员
func (u *UsersModel) IsSystemManage(userId int64) int64 {
	if userId == 1 {
		// id =1 为admin，不需要后续的判断
		return 1
	}
	var isSysManage int64
	sql := "SELECT  (CASE WHEN COUNT(*)>0  THEN 1  ELSE   0  END ) AS  isSysManege   FROM    tb_auth_post_members  WHERE  is_system_manage=1  AND   fr_user_id=?"
	u.Raw(sql, userId).First(&isSysManage)
	return isSysManage
}

func (u *UsersModel) GetUserInfo(userId int64) (info UserInfo) {
	sql := `
		SELECT
		a.id, a.real_name,a.user_name,a.phone,a.login_times,a.avatar,a.status,
		a.fr_auth_organization_post,c.title  AS   fr_auth_organization_post_name,b.is_system_manage
		FROM  tb_users   a  
		LEFT JOIN  tb_auth_post_members  b    ON  a.id=b.fr_user_id
		LEFT JOIN  tb_auth_organization_post  c    ON  a.fr_auth_organization_post=c.id
		WHERE
		a.id=? 
		ORDER  BY b.is_system_manage  DESC
		LIMIT 1
	`
	u.Raw(sql, userId).First(&info)
	return
}

// 查询用户所有的岗位信息，可能存在一人多岗位等
func (u *UsersModel) GetUserVerticalPostName(userId int) (rPathInfoId, rPathInfoName string) {
	//var pathInfoIdTmp, pathInfoNameTmp string = "", ""
	// 查询用户岗位的sql
	//sql1 := `
	//	SELECT  a.id,a.org_num,a.org_addr,a.supr_ins_num  AS  super_org_addr FROM   budget.TB_DHZQ_ORG  a  WHERE    a.id  IN (
	//	SELECT   FK_AUTH_ORGANIZATION_POST_UUID   FROM  budget.TB_AUTH_POST_MEMBERS  WHERE    fk_users_uuid='%s'
	//	)
	//	ORDER  BY    replace(a.ORG_NUM,'D','0')  ASC  ,  replace(a.SUPR_INS_NUM,'D','0')    ASC  ,  a.ORG_TYPE   ASC
	//`
	//
	//// 逐级查询用户岗位的path_info
	//sql2 := `
	//	SELECT  a.id,a.org_num,a.org_addr,a.supr_ins_num  AS super_org_addr  FROM   budget.TB_DHZQ_ORG  a  WHERE   a.org_num='%s'
	//`
	//var itemOrg PathInfoItem
	//var data []PathInfoItem
	//u.Raw(sql1,userId).Find(&data)
	//// 可能存在一人多岗位的情况
	//for index, item := range data {
	//	//fmt.Println("主数据——index", index, "item", item)
	//	pathInfoIdTmp = ""
	//	pathInfoNameTmp = ""
	//	// 根据岗位逐级获取path_info
	//	for {
	//		if item.SuperOrgAddr == "" {
	//			break
	//		}
	//		sql2Tmp := a.SqlFmt(sql2, item.SuperOrgAddr)
	//		if jsStr, err = a.Raw(sql2Tmp); len(jsStr) > 6 && err == nil {
	//			// 递归查询到的 岗位时从最后一条逐级向上查询的， 因此最后一条数据id拼接到最后
	//			if _, err = a.First(jsStr, &itemOrg); err == nil {
	//				if itemOrg.OrgNum == "" {
	//					break
	//				}
	//				pathInfoIdTmp += strconv.Itoa(int(itemOrg.Id)) + ","
	//				pathInfoNameTmp += itemOrg.OrgAddr + " / "
	//				item.SuperOrgAddr = itemOrg.SuperOrgAddr
	//				//fmt.Printf("根据主数据查询子数据 %s -：%s\n", pathInfoIdTmp, pathInfoNameTmp)
	//			} else {
	//				break
	//			}
	//		} else {
	//			break
	//		}
	//	}
	//
	//	// pathinfoID  按照从小大小排列
	//	pathInfoIdTmp = strconv.Itoa(int(item.Id)) + "," + pathInfoIdTmp + "|"
	//	// pathonfoname  按照从大到小排列
	//	pathInfoNameTmp = item.OrgAddr + " / " + pathInfoNameTmp + "|"
	//	ids := strings.Split(pathInfoIdTmp, ",")
	//	pathInfoIdTmp = ""
	//	for i := len(ids); i > 0; i-- {
	//		pathInfoIdTmp += ids[i-1] + ","
	//	}
	//
	//	names := strings.Split(pathInfoNameTmp, " / ")
	//	pathInfoNameTmp = ""
	//	for i := len(names); i > 0; i-- {
	//		pathInfoNameTmp += names[i-1] + " / "
	//	}
	//
	//	//fmt.Println("单次循环结束——userUuid：", userUuid, "pathInfoId：", pathInfoIdTmp, "pathInfoName:", pathInfoNameTmp)
	//	if index == len(data)-1 {
	//		rPathInfoId += strings.TrimLeft(pathInfoIdTmp, "|,")
	//		rPathInfoName += strings.TrimLeft(pathInfoNameTmp, "| /")
	//	} else {
	//		rPathInfoId += strings.TrimLeft(pathInfoIdTmp, "|,") + "|"
	//		rPathInfoName += strings.TrimLeft(pathInfoNameTmp, "| /") + "|"
	//	}
	//}

	rPathInfoId = strings.TrimRight(rPathInfoId, ",")
	rPathInfoName = strings.TrimRight(rPathInfoName, " / ")
	//fmt.Println("rPathInfoId:", rPathInfoId)
	//fmt.Println("rPathInfoName:", rPathInfoName)
	return
}
