package auth_menu_assign

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/model"
	authModel "ginskeleton/app/model/auth"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AssignItem 一条待分配的权限节点
type AssignItem struct {
	OrgId              int
	NodeType           string
	SystemMenuButtonId int
	SystemMenuFid      int
	Title              string
}

// AuthMenuAssignService 组织机构菜单、按钮、接口权限的批量分配服务
type AuthMenuAssignService struct {
}

// buttonTargetKey 按钮在本次分配中的唯一键：所在菜单id + 真实按钮id
type buttonTargetKey struct {
	MenuId   int
	ButtonId int
}

// orgAssignTarget 单个组织机构的分配目标
type orgAssignTarget struct {
	menus   map[int]struct{}
	buttons map[buttonTargetKey]string
}

// 事务重试次数与退避时间（仅针对死锁、锁等待超时）
const assignRetryTimes = 3

var assignRetryBackoff = []time.Duration{30 * time.Millisecond, 80 * time.Millisecond, 150 * time.Millisecond}

// 同一组织机构的分配操作串行锁等待时间（秒）
const assignLockWaitSeconds = 2

// BatchAssign 批量分配菜单、按钮权限
// 处理流程：
//  1. 归一化入参，按钮id按 TmpVal(10万) 反向还原为真实按钮id；
//  2. 一次性展开菜单祖先（依据 path_info，缺失时回退到 fid 链）；
//  3. 按组织机构id升序获取数据库命名锁，串行化同一组织的分配；
//  4. 单事务内批量写入菜单、按钮、casbin p、casbin g，失败整体回滚；
//  5. 遇到死锁/锁等待超时，按退避策略重试整个事务。
func (s AuthMenuAssignService) BatchAssign(items []AssignItem) (err error) {
	targets, err := buildAssignTargets(items)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return nil
	}

	db := model.UseDbConn("")
	if err = expandMenuAncestors(db, targets); err != nil {
		return err
	}

	orgIds := sortedOrgIds(targets)
	releaseLock, err := acquireOrgLocks(db, orgIds)
	if err != nil {
		return err
	}
	defer releaseLock()

	for attempt := 0; attempt < assignRetryTimes; attempt++ {
		err = s.assignInTransaction(db, targets)
		if err == nil {
			return nil
		}
		if !isRetryableDbError(err) || attempt == assignRetryTimes-1 {
			break
		}
		variable.ZapLog.Warn("权限分配事务发生锁冲突，准备重试",
			zap.Int("attempt", attempt+1), zap.Error(err))
		time.Sleep(assignRetryBackoff[attempt])
	}
	return err
}

// DeleteAuthFromOrg 删除已分配给组织机构的菜单或按钮权限
// 菜单删除时会级联清理其下按钮与 casbin p 策略，避免残留权限继续生效。
func (s AuthMenuAssignService) DeleteAuthFromOrg(mountMenuId, mountButtonId int, nodeType string) error {
	db := model.UseDbConn("")
	menuAssignModel := authModel.CreateAuthMenuAssignFactory("")
	return db.Transaction(func(tx *gorm.DB) error {
		switch nodeType {
		case "menu":
			if mountMenuId <= 0 {
				return errors.New("待删除的菜单挂接id不能为空")
			}
			buttonIds, err := menuAssignModel.GetMountButtonIdsByMountMenuId(tx, mountMenuId)
			if err != nil {
				return err
			}
			if len(buttonIds) > 0 {
				if err = menuAssignModel.DeleteCasbinRulesByButtonIds(tx, buttonIds); err != nil {
					return err
				}
			}
			if err = menuAssignModel.DeleteMountButtonsByMountMenuId(tx, mountMenuId); err != nil {
				return err
			}
			return menuAssignModel.DeleteMountMenu(tx, mountMenuId)
		case "button":
			if mountButtonId <= 0 {
				return errors.New("待删除的按钮挂接id不能为空")
			}
			if err := menuAssignModel.DeleteCasbinRulesByButtonIds(tx, []int{mountButtonId}); err != nil {
				return err
			}
			return menuAssignModel.DeleteMountButton(tx, mountButtonId)
		default:
			return fmt.Errorf("不支持的节点类型：%s", nodeType)
		}
	})
}

// buildAssignTargets 归一化前端提交的节点数据
func buildAssignTargets(items []AssignItem) (map[int]*orgAssignTarget, error) {
	targets := make(map[int]*orgAssignTarget)
	obtainTarget := func(orgId int) (*orgAssignTarget, error) {
		if orgId <= 0 {
			return nil, errors.New("组织机构id不能为空")
		}
		target := targets[orgId]
		if target == nil {
			target = &orgAssignTarget{
				menus:   make(map[int]struct{}),
				buttons: make(map[buttonTargetKey]string),
			}
			targets[orgId] = target
		}
		return target, nil
	}

	for _, item := range items {
		switch item.NodeType {
		case "menu":
			if item.SystemMenuButtonId <= 0 {
				return nil, errors.New("菜单id不能为空")
			}
			target, err := obtainTarget(item.OrgId)
			if err != nil {
				return nil, err
			}
			target.menus[item.SystemMenuButtonId] = struct{}{}
		case "button":
			// 前端按钮id = 真实按钮id + TmpVal，此处反向还原
			buttonId := item.SystemMenuButtonId - authModel.TmpVal
			if buttonId <= 0 {
				return nil, fmt.Errorf("按钮id不合法：%d", item.SystemMenuButtonId)
			}
			if item.SystemMenuFid <= 0 {
				return nil, errors.New("按钮所属菜单id不能为空")
			}
			target, err := obtainTarget(item.OrgId)
			if err != nil {
				return nil, err
			}
			// 按钮依赖其所属菜单，自动补齐，避免调用顺序导致分配失败
			target.menus[item.SystemMenuFid] = struct{}{}
			target.buttons[buttonTargetKey{MenuId: item.SystemMenuFid, ButtonId: buttonId}] = item.Title
		default:
			return nil, fmt.Errorf("不支持的节点类型：%s", item.NodeType)
		}
	}
	return targets, nil
}

// expandMenuAncestors 依据 path_info 展开每个目标菜单的全部祖先，避免多次单条向上查询
func expandMenuAncestors(db *gorm.DB, targets map[int]*orgAssignTarget) error {
	seed := make(map[int]struct{})
	for _, target := range targets {
		for menuId := range target.menus {
			seed[menuId] = struct{}{}
		}
	}
	if len(seed) == 0 {
		return nil
	}

	menuAssignModel := authModel.CreateAuthMenuAssignFactory("")
	allPaths := make(map[int]string)
	fidOf := make(map[int]int)
	visited := make(map[int]struct{})
	pending := sortedIntKeys(seed)

	// 正常情况下一次查询即可拿到完整 path_info；path_info 为空的旧数据继续沿 fid 向上查询，最多 6 层
	for round := 0; round < 6 && len(pending) > 0; round++ {
		queryIds := make([]int, 0, len(pending))
		for _, id := range pending {
			if _, exists := visited[id]; exists {
				continue
			}
			visited[id] = struct{}{}
			queryIds = append(queryIds, id)
		}
		if len(queryIds) == 0 {
			break
		}
		rows, err := menuAssignModel.GetMenuPathRows(db, queryIds)
		if err != nil {
			return err
		}
		next := make([]int, 0)
		for _, row := range rows {
			fidOf[row.Id] = row.Fid
			if row.PathInfo != "" {
				allPaths[row.Id] = row.PathInfo
			} else if row.Fid > 0 {
				if _, exists := visited[row.Fid]; !exists {
					next = append(next, row.Fid)
				}
			}
		}
		pending = next
	}

	for _, target := range targets {
		expanded := make(map[int]struct{}, len(target.menus))
		for menuId := range target.menus {
			expanded[menuId] = struct{}{}
			if pathInfo, exists := allPaths[menuId]; exists {
				for _, ancestorId := range parsePathIds(pathInfo) {
					expanded[ancestorId] = struct{}{}
				}
				continue
			}
			// path_info 缺失时沿 fid 链向上补齐
			current := menuId
			for depth := 0; depth < 6; depth++ {
				fid, exists := fidOf[current]
				if !exists || fid <= 0 {
					break
				}
				expanded[fid] = struct{}{}
				if pathInfo, exists := allPaths[fid]; exists {
					for _, ancestorId := range parsePathIds(pathInfo) {
						expanded[ancestorId] = struct{}{}
					}
					break
				}
				current = fid
			}
		}
		target.menus = expanded
	}
	return nil
}

// assignInTransaction 单事务内完成菜单、按钮、casbin 权限的批量写入
func (s AuthMenuAssignService) assignInTransaction(db *gorm.DB, targets map[int]*orgAssignTarget) error {
	menuAssignModel := authModel.CreateAuthMenuAssignFactory("")
	return db.Transaction(func(tx *gorm.DB) error {
		orgIdSet := make(map[int]struct{}, len(targets))
		menuIdSet := make(map[int]struct{})
		menuRows := make([]authModel.OrgMenuRow, 0)
		for orgId, target := range targets {
			orgIdSet[orgId] = struct{}{}
			for menuId := range target.menus {
				menuIdSet[menuId] = struct{}{}
				menuRows = append(menuRows, authModel.OrgMenuRow{OrgId: orgId, MenuId: menuId})
			}
		}
		if err := menuAssignModel.BatchInsertOrgMenus(tx, menuRows); err != nil {
			return err
		}

		orgIds := sortedIntKeys(orgIdSet)
		menuIds := sortedIntKeys(menuIdSet)
		menuIdMap, err := menuAssignModel.GetOrgMenuIdMap(tx, orgIds, menuIds)
		if err != nil {
			return err
		}

		// 组装按钮行
		buttonRows := make([]authModel.MountButtonRow, 0)
		mountMenuIdSet := make(map[int]struct{})
		buttonIdSet := make(map[int]struct{})
		for orgId, target := range targets {
			for key, alias := range target.buttons {
				mountMenuId, exists := menuIdMap[orgId][key.MenuId]
				if !exists {
					return fmt.Errorf("菜单[%d]未能挂接到组织机构[%d]", key.MenuId, orgId)
				}
				buttonRows = append(buttonRows, authModel.MountButtonRow{
					MountMenuId: mountMenuId,
					ButtonId:    key.ButtonId,
					Alias:       alias,
				})
				mountMenuIdSet[mountMenuId] = struct{}{}
				buttonIdSet[key.ButtonId] = struct{}{}
			}
		}
		if len(buttonRows) == 0 {
			return nil
		}
		if err = menuAssignModel.BatchInsertMountButtons(tx, buttonRows); err != nil {
			return err
		}

		mountMenuIds := sortedIntKeys(mountMenuIdSet)
		buttonIds := sortedIntKeys(buttonIdSet)
		mountButtonIdMap, err := menuAssignModel.GetMountButtonIdMap(tx, mountMenuIds, buttonIds)
		if err != nil {
			return err
		}
		apiRows, err := menuAssignModel.GetButtonApiRows(tx, menuIds, buttonIds)
		if err != nil {
			return err
		}
		apiMap := make(map[buttonTargetKey]authModel.ButtonApiRow, len(apiRows))
		for _, row := range apiRows {
			apiMap[buttonTargetKey{MenuId: row.FrAuthSystemMenuId, ButtonId: row.FrAuthButtonCnEnId}] = row
		}

		// 组装 casbin p 策略
		policyRows := make([]authModel.CasbinPolicyRow, 0)
		orgIdWithButtonSet := make(map[int]struct{})
		for orgId, target := range targets {
			for key := range target.buttons {
				mountMenuId := menuIdMap[orgId][key.MenuId]
				mountButtonId, exists := mountButtonIdMap[authModel.MountButtonKey{
					MountMenuId: mountMenuId,
					ButtonId:    key.ButtonId,
				}]
				if !exists {
					return fmt.Errorf("按钮[%d]未能挂接到组织机构[%d]的菜单[%d]", key.ButtonId, orgId, key.MenuId)
				}
				api, exists := apiMap[key]
				if !exists {
					return fmt.Errorf("按钮[%d]未配置对应的接口信息", key.ButtonId)
				}
				policyRows = append(policyRows, authModel.CasbinPolicyRow{
					OrgId:    orgId,
					Url:      api.RequestUrl,
					Method:   api.RequestMethod,
					ButtonId: mountButtonId,
				})
				orgIdWithButtonSet[orgId] = struct{}{}
			}
		}
		policyRows = deduplicatePolicies(policyRows)
		if err = menuAssignModel.BatchInsertCasbinPolicies(tx, policyRows); err != nil {
			return err
		}

		// 组装 casbin g 角色继承关系（仅处理本次分配了按钮的组织）
		orgPathRows, err := menuAssignModel.GetOrgPathRows(tx, sortedIntKeys(orgIdWithButtonSet))
		if err != nil {
			return err
		}
		return menuAssignModel.BatchInsertCasbinGroups(tx, buildGroupRows(orgPathRows))
	})
}

// deduplicatePolicies 按 (组织,接口,请求方法) 去重，与 casbin 唯一索引 idx_vp01 保持一致
func deduplicatePolicies(rows []authModel.CasbinPolicyRow) []authModel.CasbinPolicyRow {
	if len(rows) == 0 {
		return rows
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
	ret := make([]authModel.CasbinPolicyRow, 0, len(rows))
	for _, row := range rows {
		if len(ret) > 0 {
			last := ret[len(ret)-1]
			if last.OrgId == row.OrgId && last.Url == row.Url && last.Method == row.Method {
				continue
			}
		}
		ret = append(ret, row)
	}
	return ret
}

// buildGroupRows 由组织机构的 path_info 生成父子继承关系（子节点 -> 父节点）
func buildGroupRows(orgRows []authModel.OrgPathRow) []authModel.CasbinGroupRow {
	rows := make([]authModel.CasbinGroupRow, 0)
	seen := make(map[authModel.CasbinGroupRow]struct{})
	for _, orgRow := range orgRows {
		pathIds := parsePathIds(orgRow.PathInfo)
		if len(pathIds) == 0 {
			continue
		}
		for i := len(pathIds) - 1; i > 0; i-- {
			groupRow := authModel.CasbinGroupRow{ChildId: pathIds[i], ParentId: pathIds[i-1]}
			if _, exists := seen[groupRow]; exists {
				continue
			}
			seen[groupRow] = struct{}{}
			rows = append(rows, groupRow)
		}
	}
	return rows
}

// parsePathIds 解析 path_info（形如 0,1,8,9），过滤掉根节点 0
func parsePathIds(pathInfo string) []int {
	if strings.TrimSpace(pathInfo) == "" {
		return nil
	}
	ids := make([]int, 0)
	for _, segment := range strings.Split(pathInfo, ",") {
		id, err := strconv.Atoi(strings.TrimSpace(segment))
		if err != nil || id <= 0 {
			continue
		}
		ids = append(ids, id)
	}
	return ids
}

// acquireOrgLocks 按组织机构id升序获取数据库命名锁（GET_LOCK），保证同一组织的分配操作串行执行
func acquireOrgLocks(db *gorm.DB, orgIds []int) (func(), error) {
	if len(orgIds) == 0 {
		return func() {}, nil
	}
	sqlDb, err := db.DB()
	if err != nil {
		return nil, err
	}

	type heldLock struct {
		conn *sql.Conn
		name string
	}
	heldLocks := make([]heldLock, 0, len(orgIds))
	releaseAll := func() {
		for i := len(heldLocks) - 1; i >= 0; i-- {
			_, _ = heldLocks[i].conn.ExecContext(context.Background(), "SELECT RELEASE_LOCK(?)", heldLocks[i].name)
			_ = heldLocks[i].conn.Close()
		}
	}

	for _, orgId := range orgIds {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		conn, err := sqlDb.Conn(ctx)
		cancel()
		if err != nil {
			releaseAll()
			return nil, err
		}
		lockName := fmt.Sprintf("auth_menu_assign_org_%d", orgId)
		var acquired sql.NullInt64
		lockCtx, lockCancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = conn.QueryRowContext(lockCtx, "SELECT GET_LOCK(?, ?)", lockName, assignLockWaitSeconds).Scan(&acquired)
		lockCancel()
		if err != nil {
			_ = conn.Close()
			releaseAll()
			return nil, err
		}
		if !acquired.Valid || acquired.Int64 != 1 {
			_ = conn.Close()
			releaseAll()
			return nil, fmt.Errorf("组织机构[%d]正在被其他请求分配权限，请稍后重试", orgId)
		}
		heldLocks = append(heldLocks, heldLock{conn: conn, name: lockName})
	}
	return releaseAll, nil
}

// isRetryableDbError 仅对 MySQL 死锁(1213)、锁等待超时(1205)重试
func isRetryableDbError(err error) bool {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		return mysqlErr.Number == 1213 || mysqlErr.Number == 1205
	}
	return false
}

// sortedOrgIds 返回升序的组织机构id，保证加锁顺序一致
func sortedOrgIds(targets map[int]*orgAssignTarget) []int {
	set := make(map[int]struct{}, len(targets))
	for orgId := range targets {
		set[orgId] = struct{}{}
	}
	return sortedIntKeys(set)
}

// sortedIntKeys 将 map 的 key 升序输出
func sortedIntKeys(set map[int]struct{}) []int {
	ret := make([]int, 0, len(set))
	for key := range set {
		ret = append(ret, key)
	}
	sort.Ints(ret)
	return ret
}
