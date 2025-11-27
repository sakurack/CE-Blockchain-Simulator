// 碳积分节点类型定义
// Carbon Credit Node Types Definition

package core

// 节点类型枚举
type NodeType int

const (
	EnterpriseNode NodeType = iota // 企业节点
	ApprovalNode                   // 审批节点
	SupervisorNode                 // 监管节点
)

// 企业规模枚举
type EnterpriseScale int

const (
	LargeEnterprise  EnterpriseScale = iota // 大型企业
	MediumEnterprise                        // 中型企业
	SmallEnterprise                         // 小型企业
)

