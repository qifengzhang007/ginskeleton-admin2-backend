package wf

import (
	"encoding/json"
	"fmt"
	"ginskeleton/app/global/variable"
	"sort"
	"strings"

	"go.uber.org/zap"
)

// 事件系统比较复杂，将相关的数据类型独立出来

// 获取工作流设计图和元素绑定事件全部信息
// @param wfDesignJson 工作流设计图 json 字符串
// @param wfEleEventJson 工作流元素绑定事件 json 字符串
// @return ApproveNodes 工作流设计图和元素绑定事件全部信息
func GetWfDesignGraphAndEleEventAllData(wfDesignJson, wfEleEventJson string) (wfDesignGraph ApproveNodes, wfEleEvent WfEleBindEvent, err error) {

	// 解析工作流设计图
	wfDesignGraph, err = ParseWfDesignGraph(wfDesignJson)
	if err != nil {
		return wfDesignGraph, wfEleEvent, err
	}
	// 解析工作流元素绑定事件
	wfEleEvent, err = ParseWfElementEvent(wfEleEventJson)
	if err != nil {
		return wfDesignGraph, wfEleEvent, err
	}
	// 将节点的连线 - 按照优先级 desc 排序
	for index, node := range wfDesignGraph.Nodes {
		if len(node.Properties.LinesPre) > 1 {
			wfDesignGraph.Nodes[index].Properties.LinesPre = NodeLineSortByPriorityDesc(node.Properties.LinesPre, wfEleEvent.WfNodeSet.NodeEventExecSort)
		}
		if len(node.Properties.LinesNext) > 1 {
			wfDesignGraph.Nodes[index].Properties.LinesNext = NodeLineSortByPriorityDesc(node.Properties.LinesNext, wfEleEvent.WfNodeSet.NodeEventExecSort)
		}
	}
	return
}

// 根据当前审批节点id，结合流程设计图、事件设计系统，解析出当前审批节点的所有sql事件(wfNext、wfBack、wfLeave)、当前节点连接线(prevLine、nextLine)的所有sql事件
// 目前主要用于定时节点使用 - 后端解析流程图、驱动流程执行(前进、后退)
// @param wfAction 审批操作类型(wfNext、wfBack)
// @param nodeId 审批节点id
// @param wfDesignGraph 工作流设计图
// @param wfEleEvent 工作流元素绑定事件
// @return []ApproveNodeBindSql 审批节点的所有sql事件
func GetAllSqlEventByNodeId(wfAction, nodeId string, wfDesignGraph ApproveNodes, wfEleEvent WfEleBindEvent) (res []ApproveNodeBindSql) {
	// 以提交动(wfNext)作为例：
	// 1、根据审批节点直接找到绑定的sql事件(wfNext、wfLeave)
	for _, item := range wfEleEvent.WfNodeSet.NodeEventSet {
		if strings.HasSuffix(item.NodeID, nodeId) {
			for _, item2 := range item.Events {
				if wfAction == "wfNext" {
					if item2.Type == "wfNext" {
						if item2.IsActive && len(item2.SqlCode) > 5 {
							res = append(res, ApproveNodeBindSql{
								NodeId:    item.NodeID,
								EventType: item2.Type,
								SqlCode:   item2.SqlCode,
							})
						}
					}
					if item2.Type == "wfLeave" {
						if item2.IsActive && len(item2.SqlCode) > 5 {
							res = append(res, ApproveNodeBindSql{
								NodeId:    item.NodeID,
								EventType: item2.Type,
								SqlCode:   item2.SqlCode,
							})
						}
					}
				} else if wfAction == "wfBack" {
					if item2.Type == "wfBack" {
						if item2.IsActive && len(item2.SqlCode) > 5 {
							res = append(res, ApproveNodeBindSql{
								NodeId:    item.NodeID,
								EventType: item2.Type,
								SqlCode:   item2.SqlCode,
							})
						}
					}
				}
			}
		}
	}

	return res
}

// 2、审批节点的连接线(nextLine) - sql事件(wfNext)
func GetApproveNodeLinesByNodeId(wfAction, nodeId string, wfDesignGraph ApproveNodes) (lineType string, res []string) {
	for _, item := range wfDesignGraph.Nodes {
		if item.ID == nodeId {
			if wfAction == "wfNext" {
				lineType = "linesNext"
				res = append(res, item.Properties.LinesNext...)
			} else if wfAction == "wfBack" {
				lineType = "linesPre"
				res = append(res, item.Properties.LinesPre...)
			}
		}
	}
	return lineType, res
}

// 1、解析出前端流程图信息为后端结构体
func ParseWfDesignGraph(wfDesignJson string) (wfDesignGraph ApproveNodes, err error) {
	if err := json.Unmarshal([]byte(wfDesignJson), &wfDesignGraph); err != nil {
		variable.ZapLog.Error("解析前端流程图信息为后端结构体失败", zap.Error(err))
		return wfDesignGraph, err
	}
	return
}

// 前端界面设计的流程图审批节点、连接线 - 关键信息
type ApproveNodes struct {
	Nodes []Nodes `json:"nodes"`
}
type Nodes struct {
	ID         string     `json:"id"`
	Type       string     `json:"type"`
	Properties Properties `json:"properties"`
	Text       Text       `json:"text"`
}

type Properties struct {
	BizType   string          `json:"bizType"`
	LinesPre  []string        `json:"linesPre"`
	LinesNext []string        `json:"linesNext"`
	NodesPre  []PreOrNextNode `json:"nodesPre"`
	NodesNext []PreOrNextNode `json:"nodesNext"`
}
type Text struct {
	X     float32 `json:"x"`
	Y     float32 `json:"y"`
	Value string  `json:"value"`
}

// 前一个、下一个节点信息
type PreOrNextNode struct {
	NodeID   string `json:"nodeId"`
	NodeType string `json:"nodeType"`
	NodeName string `json:"nodeName"`
}

// 前端界面设计的流程图节点、连接线元素绑定的事件-关键信息

// 2、解析出前端元素(节点、连接线)绑定的事件为后端结构体
func ParseWfElementEvent(wfEleEventJson string) (wfEleEvent WfEleBindEvent, err error) {
	if err := json.Unmarshal([]byte(wfEleEventJson), &wfEleEvent); err != nil {
		variable.ZapLog.Error("解析前端元素绑定事件为后端结构体失败", zap.Error(err))
		return wfEleEvent, err
	}
	return
}

// 3. 根据当前节点id - 解析出下一个审批节点信息
func GetNextApproveNodeInfo(nodeId string, wfDesignGraph ApproveNodes) (nextNode PreOrNextNode) {
	for _, item := range wfDesignGraph.Nodes {
		if item.ID == nodeId {
			if len(item.Properties.LinesNext) > 0 {
				nextNode = item.Properties.NodesNext[0]
			}
		}
	}
	return
}

// ============================================
// 以上 json 对应的 go 结构体定义
// 说明：前端 js 的 map 序列化后变成 [key, value] 形式的数组，
// 因此部分字段需要实现自定义的 UnmarshalJSON 才能正确反序列化。
// ============================================

// WfEleBindEvent 前端序列化后的 json 整体结构（最外层）
type WfEleBindEvent struct {
	WfNodeSet WfNodeSet `json:"wfNodeSet"`
}

// WfNodeSet 流程节点设置
type WfNodeSet struct {
	NodeEventExecSort []NodeEventExecSort `json:"nodeEventExecSort"` // 节点事件执行顺序
	NodeEventSet      []NodeEventSet      `json:"nodeEventSet"`      // 节点/连接线绑定的事件集合
	NodeJoinUsersSet  []NodeJoinUsersSet  `json:"nodeJoinUsersSet"`  // 节点参与人设置
}

// NodeEventExecSort 节点事件执行顺序，原始 json 格式：["nodeId", 排序值]
type NodeEventExecSort struct {
	NodeID string `json:"nodeId"`
	Sort   int    `json:"sort"`
}

// UnmarshalJSON 解析 [key, value] 形式的数组
func (n *NodeEventExecSort) UnmarshalJSON(data []byte) error {
	var arr []json.RawMessage
	if err := json.Unmarshal(data, &arr); err != nil {
		return err
	}
	if len(arr) != 2 {
		return fmt.Errorf("NodeEventExecSort 格式错误, 期望 [nodeId, sort], 实际: %s", string(data))
	}
	if err := json.Unmarshal(arr[0], &n.NodeID); err != nil {
		return err
	}
	return json.Unmarshal(arr[1], &n.Sort)
}

// NodeEventSet 节点/连接线绑定的事件集合，原始 json 格式：["nodeId", [事件列表]]
type NodeEventSet struct {
	NodeID string      `json:"nodeId"`
	Events []NodeEvent `json:"events"`
}

// UnmarshalJSON 解析 [key, value] 形式的数组
func (n *NodeEventSet) UnmarshalJSON(data []byte) error {
	var arr []json.RawMessage
	if err := json.Unmarshal(data, &arr); err != nil {
		return err
	}
	if len(arr) != 2 {
		return fmt.Errorf("NodeEventSet 格式错误, 期望 [nodeId, events], 实际: %s", string(data))
	}
	if err := json.Unmarshal(arr[0], &n.NodeID); err != nil {
		return err
	}
	return json.Unmarshal(arr[1], &n.Events)
}

// NodeEvent 单个事件（如：退回、保存、提交、离开节点等）
type NodeEvent struct {
	Type     string `json:"type"`     // 事件类型：wfBack、wfSave、wfBeforeNext、wfNext、wfNextAfter、wfLeave
	Action   string `json:"action"`   // 事件名称（界面显示）
	IsActive bool   `json:"isActive"` // 是否启用
	JsCode   string `json:"jsCode"`   // 前端执行的 js 代码
	SqlCode  string `json:"sqlCode"`  // 后端执行的 sql 代码
}

// NodeJoinUsersSet 节点参与人设置，原始 json 格式：["nodeId", {参与人配置}]
type NodeJoinUsersSet struct {
	NodeID string              `json:"nodeId"`
	Config NodeJoinUsersConfig `json:"config"`
}

// UnmarshalJSON 解析 [key, value] 形式的数组
func (n *NodeJoinUsersSet) UnmarshalJSON(data []byte) error {
	var arr []json.RawMessage
	if err := json.Unmarshal(data, &arr); err != nil {
		return err
	}
	if len(arr) != 2 {
		return fmt.Errorf("NodeJoinUsersSet 格式错误, 期望 [nodeId, config], 实际: %s", string(data))
	}
	if err := json.Unmarshal(arr[0], &n.NodeID); err != nil {
		return err
	}
	return json.Unmarshal(arr[1], &n.Config)
}

// NodeJoinUsersConfig 节点参与人配置
type NodeJoinUsersConfig struct {
	ApproveMethod int            `json:"approveMethod"` // 审批方式
	ApproveUsers  ApproveUsers   `json:"approveUsers"`  // 审批人设置
	ExcludeUsers  []NodeUserItem `json:"excludeUsers"`  // 排除的人员（示例为空数组，结构按用户列表处理）
}

// ApproveUsers 审批人设置
type ApproveUsers struct {
	SetUserList              []NodeUserItem `json:"setUserList"`              // 指定的用户列表
	SetPostList              []NodePostItem `json:"setPostList"`              // 指定的岗位列表
	FindUserBySqlExpr        string         `json:"findUserBySqlExpr"`        // 通过 sql 表达式查找用户
	FindUserBySqlExprReplace string         `json:"findUserBySqlExprReplace"` // sql 表达式中的替换变量
}

// NodeUserItem 用户信息
type NodeUserItem struct {
	ID       int    `json:"id"`
	UserName string `json:"user_name"`
	RealName string `json:"real_name"`
}

// NodePostItem 岗位信息（示例中为空数组，字段待前端实际数据确认后补充）
type NodePostItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// 节点上的连接线与优先级
type NodeLine struct {
	LineId   string `json:"lineId"`
	Priority int    `json:"priority"`
}

// 3、当前节点连接- 按照优先级倒序排序
func NodeLineSortByPriorityDesc(originLineSlice []string, designGraphLineList []NodeEventExecSort) (descLines []string) {

	// 1、首先将节点的连接线转为结构体存储，优先级默认为0
	var tmpOriginLines = make([]NodeLine, len(originLineSlice))
	for i, lineId := range originLineSlice {
		tmpOriginLines[i] = NodeLine{
			LineId:   lineId,
			Priority: 0,
		}
	}

	//2、根据设计图原始值，查询、匹配连接线优先级
	for index, item := range tmpOriginLines {
		for _, designItem := range designGraphLineList {
			if designItem.NodeID == item.LineId {
				tmpOriginLines[index].Priority = designItem.Sort
			}
		}
	}

	// 3、根据优先级倒序排序
	sort.SliceStable(tmpOriginLines, func(i, j int) bool {
		return tmpOriginLines[i].Priority > tmpOriginLines[j].Priority
	})

	// 4、返回排序后的连接线ID列表
	for _, item := range tmpOriginLines {
		descLines = append(descLines, item.LineId)
	}
	return descLines
}
