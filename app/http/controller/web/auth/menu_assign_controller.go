package auth

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/global/variable"
	"ginskeleton/app/http/validator/web/auth/system_menu/data_type"
	modeAuth "ginskeleton/app/model/auth"
	"ginskeleton/app/service/auth_menu_assign"
	"ginskeleton/app/service/auth_system_menu"
	"ginskeleton/app/utils/response"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type SystemMenuAssignController struct {
}

// 待分配的系统菜单以及挂接的按钮
func (a *SystemMenuAssignController) SystemMenuButtonAllList(context *gin.Context) {

	totalCounts, showList := modeAuth.CreateAuthMenuAssignFactory("").GetSystemMenuButtonList()
	if totalCounts > 0 && showList != nil {
		response.Success(context, consts.CurdStatusOkMsg, gin.H{"counts": totalCounts, "data": (&auth_system_menu.AuthSystemMenuService{}).SystemMenuButtonToTree2(showList)})
	} else {
		response.Fail(context, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}

// 已分配给部门、岗位的系统菜单，以及菜单挂接的按钮
func (a *SystemMenuAssignController) AssignedToOrgPostMenuButton(context *gin.Context) {
	orgPostId := context.GetFloat64(consts.ValidatorPrefix + "org_post_id")

	totalCounts, showList := modeAuth.CreateAuthMenuAssignFactory("").GetAssignedMenuButtonList(int(orgPostId))
	if totalCounts > 0 && showList != nil {
		response.Success(context, consts.CurdStatusOkMsg, gin.H{"counts": totalCounts, "data": (&auth_system_menu.AuthSystemMenuService{}).AssginedMenuButtonToTree(showList)})
	} else {
		response.Fail(context, consts.CurdSelectFailCode, consts.CurdSelectFailMsg, "")
	}
}

// 为组织机构（部门、岗位）分配权限
func (a *SystemMenuAssignController) AssignAuthToOrg(context *gin.Context) {
	items := make([]auth_menu_assign.AssignItem, 0)
	appendItems := func(value interface{}) {
		if list, ok := value.(data_type.MenuButtonList); ok {
			for _, item := range list {
				items = append(items, auth_menu_assign.AssignItem{
					OrgId:              int(item.OrgPostId),
					NodeType:           item.NodeType,
					SystemMenuButtonId: int(item.SystemMenuButtonId),
					SystemMenuFid:      int(item.SystemMenuFid),
					Title:              item.Title,
				})
			}
		}
	}
	if value, exists := context.Get("auth_assign_menu_list"); exists {
		appendItems(value)
	}
	if value, exists := context.Get("auth_assign_button_list"); exists {
		appendItems(value)
	}

	if err := (&auth_menu_assign.AuthMenuAssignService{}).BatchAssign(items); err != nil {
		variable.ZapLog.Error("权限分配失败", zap.Error(err))
		response.Fail(context, consts.AuthAssginFailCode, consts.AuthAssginFailMsg, "")
		return
	}
	response.Success(context, consts.AuthAssginOkMsg, "")
}

// 删除已经分配给组织机构（部门、岗位）的权限
func (a *SystemMenuAssignController) DeleteAuthFromOrg(context *gin.Context) {
	postMountHasMenuId := context.GetFloat64(consts.ValidatorPrefix + "post_mount_has_menu_id")
	postMountHasMenuButtonId := context.GetFloat64(consts.ValidatorPrefix + "post_mount_has_menu_button_id")
	nodeType := context.GetString(consts.ValidatorPrefix + "node_type")

	err := (&auth_menu_assign.AuthMenuAssignService{}).DeleteAuthFromOrg(int(postMountHasMenuId), int(postMountHasMenuButtonId), nodeType)
	if err != nil {
		variable.ZapLog.Error("权限删除失败", zap.Error(err))
		response.Fail(context, consts.AuthDelFailCode, consts.AuthDelFailMsg, "")
		return
	}
	response.Success(context, consts.AuthDelOkMsg, "")
}
