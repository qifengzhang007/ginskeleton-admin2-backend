package demo_table_sub_table_vali

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/http/controller/web/demo_table_sub_table_ctrl"
	"ginskeleton/app/http/validator/core/data_transfer"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

type ChildrenList struct {
	FkEmployeeLevelId int `binding:"required,gt=0"  form:"fk_employee_level_id" json:"fk_employee_level_id"`
}

func (e ChildrenList) CheckParams(context *gin.Context) {
	//1.基本的验证规则没有通过
	if err := context.ShouldBind(&e); err != nil {
		response.ValidatorError(context, err)
		return
	}

	//  该函数主要是将本结构体的字段（成员）按照 consts.ValidatorPrefix+ json标签对应的 键 => 值 形式直接传递给下一步（控制器）
	extraAddBindDataContext := data_transfer.DataAddContext(e, consts.ValidatorPrefix, context)
	if extraAddBindDataContext == nil {
		response.ErrorSystem(context, "EmployeeLevelValiChildrenList 表单验证器json化失败", "")
	} else {
		// 验证完成，调用控制器,并将验证器成员(字段)递给控制器，保持上下文数据一致性
		(&demo_table_sub_table_ctrl.TbSubTbCtrl{}).ChildrenList(extraAddBindDataContext)
	}
}
