package operate_log

import (
	"ginskeleton/app/global/variable"
	"ginskeleton/app/model"

	"go.uber.org/zap"
)

// 创建 OperateLogFactory
// 参数说明： 传递空值，默认使用 配置文件选项：UseDbType（mysql）
func CreateOperateLogFactory(sqlType string) *OperateLogModel {
	return &OperateLogModel{BaseModel: model.BaseModel{DB: model.UseDbConn(sqlType)}}
}

type OperateLogModel struct {
	model.BaseModel
	UserId      int64  `json:"user_id"`      // 操作人用户ID
	UserName    string `json:"user_name"`    // 操作人用户名
	Method      string `json:"method"`       // 请求方式
	Path        string `json:"path"`         // 请求路由地址
	QueryParams string `json:"query_params"` // URL查询参数(json)
	BodyParams  string `json:"body_params"`  // 请求体参数(脱敏后json)
	Ip          string `json:"ip"`           // 客户端IP
	UserAgent   string `json:"user_agent"`   // 浏览器UserAgent
	HttpStatus  int    `json:"http_status"`  // 响应状态码
}

// 表名
func (o *OperateLogModel) TableName() string {
	return "tb_operate_log"
}

// 写入一条操作日志（created_at、updated_at 由数据库默认值自动生成）
func (o *OperateLogModel) Create(item *OperateLogModel) bool {
	if item == nil {
		return false
	}
	sql := "INSERT INTO tb_operate_log(user_id,user_name,method,path,query_params,body_params,ip,user_agent,http_status) VALUES (?,?,?,?,?,?,?,?,?)"
	result := o.Exec(sql, item.UserId, item.UserName, item.Method, item.Path, item.QueryParams, item.BodyParams, item.Ip, item.UserAgent, item.HttpStatus)
	if result.Error != nil {
		variable.ZapLog.Error("OperateLogModel 数据新增出错", zap.Error(result.Error))
		return false
	}
	return true
}

// 根据关键词查询操作日志表的条数（关键词模糊匹配：用户名、url、form、body 参数）
func (o *OperateLogModel) getCounts(userName, url, params string) (counts int64) {
	sql := "select  count(*) as counts from tb_operate_log WHERE  ( user_name like ? and path like ? and (query_params like ? or body_params like ?) ) "
	if _ = o.Raw(sql, "%"+userName+"%", "%"+url+"%", "%"+params+"%", "%"+params+"%").First(&counts); counts > 0 {
		return counts
	} else {
		return 0
	}
}

// 查询（根据关键词模糊查询：用户名、url、form、body 参数）
func (o *OperateLogModel) List(userName, url, params string, limitStart, limitItems int) (totalCounts int64, temp []OperateLogModel) {
	totalCounts = o.getCounts(userName, url, params)
	if totalCounts > 0 {
		sql := `
			SELECT  a.id, a.user_id, a.user_name, a.method, a.path, a.query_params, a.body_params, a.ip, a.user_agent, a.http_status, a.created_at, a.updated_at   
			FROM  tb_operate_log a  WHERE  ( a.user_name LIKE ? AND  a.path LIKE ? AND  (a.query_params LIKE ? OR a.body_params LIKE ?) ) ORDER BY a.id DESC  LIMIT ?,?
		`
		if res := o.Raw(sql, "%"+userName+"%", "%"+url+"%", "%"+params+"%", "%"+params+"%", limitStart, limitItems).Find(&temp); res.RowsAffected > 0 {
			return totalCounts, temp
		} else {
			return totalCounts, nil
		}
	}
	return 0, nil
}
