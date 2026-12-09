## 工作流设计与核心功能介绍

### 工作流设计器基本功能
该部分功能都在前端界面，开发者可以透过拖拽形式，很快设计一个工作流审批的模板。你也可以点击内置的模板，快速查看相关的示例，快速上手。
- 设计器提供的主要功能：  
1、审批节点：开始节点、审批节点、分支节点、合并节点、延时节点(定时节点)、结束节点 。  
2、选中审批节点可以设置 > "页面属性设置"，主要用于控制当前节点的审批人对于界面字段的可见性、操作的读写权限等。  
3、选中审批节点可以设置 > "参与人设置"。  
3、1 **审批方式**
- 单人单审：审批人只能选择一个，不能选择多个。
- 多人单审：审批人可以选择多个，任意一个审批人审批通过=完全通过，流程就会执行到下一步。
- 多人并审：审批人可以选择多个，所有人审批通过=完全通过，流程才会执行到下一步。
- 多人串申：审批人可以选择多个，所有人按照顺序依次审批通过=完全通过，流程才会执行到下一步。  
3、2 **审批人设置**
- 固定人员：审批人只能选择固定人员，不能选择动态人员。
- 指定岗位(角色): 选择岗位，系统自动根据岗位选择审批人。
- sql 动态查询:  可以编写sql表达式，程序执行sql表达式，根据返回获取审批人。
3、3 **排除审批人员**
- 从所有审批人中排除指定人员。

## 工作流事件系统功能

1、工作流审批时，最强大、最复杂的是事件系统(JS、SQL事件),现将所有类型的事件列出来，方便开发者对照不同类型的审批节点与关联事件的执行机制、顺序。

### 审批节点、连接线事件的执行机制与顺序

| 功能 | 描述  |
| --- | ---|
| wfBack(退回)          | 当流程被退回时，相关的js、sql事件分别会在前端——>后端被执行，退回事件支持绑定在审批节点以及连接线(Line)上，如果都设置了，那么相关的事件都会被执行,事件执行顺序为审批节点——>连接线(Line)                               |
| wfSave(保存)          | 当流程被保存时，相关的js、sql事件分别会在前端、后端被执行                                                                                                       |
| wfBeforeNext(加签(前置) | 点击了 加签(前置)按钮提交流程，会触发该事件以及经过的连接线事件                                                                                                     |
| wfNext(提交)          | 点击了 提交按钮 提交流程，会触发该事件，提交事件支持在审批节点以及经过的连接线(Line)上，如果都设置了，那么相关的事件都会被执行，事件执行顺序为审批节点——>连接线(Line)                                           |
| wfNextAfter加签(后置)   | 点击了 加签(后置)按钮提交流程，会触相关事件以及经过的连接线事件                                                                                                     |
| wfLeave(离开节点)       | 离开节点事件的触发是自动的，当流程审批节点的最后一个人审批完成时，只会被执行一次， 离开事件属于审批节点的事件，在普通的提交、加签动作之后，但是在连接线(Line)事件之前执行。                                             |
| Line事件              | 审批节点的连接线也支持绑定事件，当审批节点的动作按钮绑定的事件执行完毕，流程经过连接线时，才会执行审批节点连接线(Line)上的事件。如果连接线处于合并、分支节点上，那么公共线上绑定的事件只会被执行一次，所有独立的分支线绑定的事件，只要审批过程经过该线，就会被执行。 |

简要总结 ——> 事件总体执行逻辑为：审批节点动作事件，例如：保存、提交、加签(前置、后置)——>节点离开事件(自动执行)——> 经过的连接线事件。

### 前端JS事件说明

js 表达式会被包裹在一个可执行动态js代码的匿名函数中去执行，因此建议开发者在编写js代码时，必须根据上下文逻辑，严格判断代码是否执行正确，明确返回 true、false。\
以下js代码会被执行函数强制返回 true，以保证流程继续执行：\
1、如果开发者编写的js代码，只有一句 console.log("测试输出") ,被匿名函数执行以后的返回值为 undefined , 执行该代码的匿名函数会强制转为 true 。\
2、如果开发者编写的js表达式没有任何内容，也会被匿名函数强制转为 true 。\
3、开发者编写的其他非空js表达式代码，匿名函数执行代码以后，只有代码本身出错、开发者明确返回 false，执行动态代码的匿名函数才会捕获，返回 false，代码会被终止，其余情况的解雇均已实际执行结果为准。

前端JS事件执行获取业务表单的数据时，请通过固定表达式：propFormPage.value.curdFormData  获取当前业务表单的所有字段值.
不同的业务表单有什么字段，可以在浏览器直接通过 console.log(propFormPage.value.curdFormData) 查看，然后直接使用，相关示例如下：

```jsExpre
###  前端表单变量获取与替换
// ${ propFormPage.value.curdFormData.id }  表示获取业务表单的id字段
// 其他字段依次类推，例如： ${ propFormPage.value.curdFormData.cn_name } 
// 流程设计器编写后端sql事件的示例语法：
UPDATE   tb_demo001   set  status=4 , remark ='初审节点连接线上的sql ====> ${ propFormPage.value.curdFormData.id } '   where   id >= ${ propFormPage.value.curdFormData.id }  

 // 前端通过 ${curLoginUserInfo} 可获取的登陆人完整字段：
{
    "id": 1,
    "uuid": "1",
    "user_name": "admin",
    "real_name": "管理员",
    "avatar": "avatar_20250110100654_9612.png",
    "fullAvatarUrl": "https://xxxx.com.cn/minio/avatar_20250110100654_9612.png",
    "login_times": 1898,
    "phone": "15804031256",
    "fk_auth_organization_post_uuid": "500065",
    "fk_auth_organization_post_name": "xxxx股份有限公司 / 系统管理员",
    "is_moc_status": 0,
    "mocUserResourceToken": "",
    "is_system_manage": 1
}
UPDATE   tb_demo001   set  remark='开发测试当前登录人信息'  where  created_user_uuid='${curLoginUserInfo.uuid}'


// 前端直接修改表单字段值示例语法：
propFormPage.value.curdFormData.updated_at = new Date().toLocaleString();  // 给表单字段updated_at赋值
//EXAMPLE 为当前表单页面设置js事件表达式
console.log("js事件表达式");  // 可以直接编写js代码
propFormPage.value.curdFormData.updated_at = new Date().toLocaleString();  // 给表单字段赋值
// 设置状态为已保存
propFormPage.value.curdFormData.status = 1; // 给表单字段赋值
//EXAMPLE
```

### 后端事件表达式说明

前端js表达式可以获取业务表单的全部字段，可以判断值、修改值等操作，非常全面。  
但是如果是流程中的定时节点，那么它只能执行后端sql事件，不能执行前端js事件，这个时候，如果涉及到sql表达式，也存在表单字段值的获取问题，请通过后端提供的有限字段获取值操作。  
虽然后端sql表达式提供的字段有限，但是通过有限字段可以查询出其他更多字段的值，从而实现了更大范围的业务功能扩展。  
```sqlExpre
// 后端当前流程审批表字段的获取与替换
// 该场景主要针对定时节点开发 ，其他节点也可以使用该语法替换，但是后端提供的变量没有前端表单对象丰富。

示例语法：
前端在定时审批节点编写sql表达式：
update   tb_demo001  set  remark =concat('延迟节点 - wfNext 提交事件',${tb_wf_approve_step_current.wf_title} ) where id=${tb_wf_approve_step_current.form_id_uuid}

后端替换规则： ${审批当前步骤表.字段}，例如：
${tb_wf_approve_step_current.wf_title}

当前步骤表中可使用的所有字段如下：
表.字段 ——> 
${tb_wf_approve_step_current.id}  // 表示流程在当前审批表中最新审批节点(最新记录)对应的表id
${tb_wf_approve_step_current.fid}
${tb_wf_approve_step_current.approve_method}
${tb_wf_approve_step_current.wf_title}
${tb_wf_approve_step_current.wf_sub_title}
${tb_wf_approve_step_current.wf_approve_no}
${tb_wf_approve_step_current.wf_page_code}
${tb_wf_approve_step_current.form_id_uuid}
${tb_wf_approve_step_current.wf_node_type}
${tb_wf_approve_step_current.wf_cur_node_id}
${tb_wf_approve_step_current.wf_cur_node_title}
${tb_wf_approve_step_current.approve_method_name}

// 以上字段的具体格式可以通过sql查询：
select   *  from tb_wf_approve_step_current  order  by   id desc 

// 当获取当前流程审批表字段以后，就可以获取关联的业务表id字段(form_id_uuid), 从而获取更多的业务表字段，进行业务扩展。


```

## 完整开发一个流程的步骤

### 前端部分


### 后端部分


