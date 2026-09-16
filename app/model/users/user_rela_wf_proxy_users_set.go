package users

import "ginskeleton/app/model/wf"

// 本文件主要功能：当用户设置了流程代理人，那么在本文件中处理相关的数据库操作
// 需求场景：
// 1、第一次设置代理人时，前一次的代理人应该为空值，那么使用代理人参数 wfProxyUserId 代替 已有的审批人
// 2、当用户取消代理人时，前一次的代理人应该有值，那么使用 wfProxyUserId  代替 前一次的代理人userId
// 以上场景最终统一交给 wf.SetProxyUser 处理（其参数约定：第一个参数必须是原始审批人id，第二个参数传 0 表示取消代理）
// @Description: 设置用户流程代理人
// @param: userId 原始流程审批人
// @param: wfPreProxyUserId 上一次设置过的流程代理人id，0 表示之前没有设置过代理人
// @param: wfProxyUserId 最新的流程代理人id，0 表示取消代理人（还原为原始审批人）
// @return: 是否成功
func (u *UsersModel) SetWfProxyUsers(userId int, wfPreProxyUserId int, wfProxyUserId int) bool {
	// 参数边界校验：userId 必须为有效的原始审批人；代理人id不能为负数；自己不能代理自己
	if userId <= 0 || wfProxyUserId < 0 || userId == wfProxyUserId {
		return false
	}
	// 代理人没有发生变化(例如：之前未设置代理人、本次也未设置)，无需处理，避免产生无意义的流转记录
	if wfPreProxyUserId == wfProxyUserId {
		return true
	}
	// 三种场景统一处理：
	// 1、第一次设置代理人：wfPreProxyUserId=0 且 wfProxyUserId>0，原始审批人的未审批记录替换为代理人
	// 2、取消代理人：wfPreProxyUserId>0 且 wfProxyUserId=0，代理人替换回原始审批人
	// 3、更新代理人：wfPreProxyUserId>0 且 wfProxyUserId>0，上一次的代理人替换为本次的代理人
	return wf.CreateWfApproveActionFactory("").SetProxyUser(userId, wfProxyUserId)
}
