package register_validator

import (
	"ginskeleton/app/core/container"
	"ginskeleton/app/global/consts"
	"ginskeleton/app/http/validator/api/home"
)

// 各个业务模块验证器必须进行注册（初始化），程序启动时会自动加载到容器
// 注意：containers 底层是一个 map，在整个项目中只有一个实例，api注册的验证器和web注册的验证器共用，
// 因此，如果一个表单参数验证器校验的参数相同，那么在api和web中只需要注册一次即可。
func ApiRegisterValidator() {
	//创建容器
	containers := container.CreateContainersFactory()

	//  key 按照前缀+模块+验证动作 格式，将各个模块验证注册在容器
	var key string

	// 注册门户类表单参数验证器
	key = consts.ValidatorPrefix + "HomeNews"
	containers.Set(key, home.News{})

}
