// 碳积分交易扩展
// Carbon Credit Transaction Extension

package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"time"
)

// 碳积分交易类型
type CarbonTxType int

const (
	CarbonTrade    CarbonTxType = iota // 碳积分交易
	CarbonConsume                      // 碳积分消费
	CarbonAllocate                     // 碳积分分配
)

// 碳积分交易结构 - 扩展原有Transaction
type CarbonTransaction struct {
	*Transaction // 嵌入原有交易结构

	// 碳积分特有字段
	TxType        CarbonTxType  // 交易类型
	CarbonAmount  *big.Int      // 碳积分数量（吨CO2）
	TradingPrice  *big.Int      // 交易价格（可选）
	ExpiryTime    time.Time     // 积分过期时间
	TradingReason string        // 交易原因
	EmissionData  *EmissionData // 排放数据

	// 审批信息
	ApprovalStatus  ApprovalStatus // 审批状态
	ApprovalTime    time.Time      // 审批时间
	ApprovalNodeID  string         // 审批节点ID
	RejectionReason string         // 拒绝原因

	// 阈值检查结果
	ThresholdCheckPassed bool     // 阈值检查是否通过
	ThresholdViolations  []string // 违反的阈值规则
	ComplianceScore      int      // 合规评分 (0-100)
}

// 排放数据结构
type EmissionData struct {
	CurrentEmission     *big.Int  // 当前排放量
	MonthlyAverage      *big.Int  // 月平均排放量
	AnnualQuota         *big.Int  // 年度配额
	UsedQuota           *big.Int  // 已使用配额
	RemainingQuota      *big.Int  // 剩余配额
	LastMeasurementTime time.Time // 最后测量时间
}

// 审批状态枚举
type ApprovalStatus int

const (
	PendingApproval ApprovalStatus = iota // 待审批
	Approved                              // 已批准
	Rejected                              // 已拒绝
	AutoApproved                          // 自动批准
)

// 创建碳积分交易
func NewCarbonTransaction(sender, recipient string, carbonAmount *big.Int, txType CarbonTxType, reason string) *CarbonTransaction {
	// 创建基础交易（value设为0，因为我们使用CarbonAmount）
	baseTx := NewTransaction(sender, recipient, big.NewInt(0), 0, time.Now())

	carbonTx := &CarbonTransaction{
		Transaction:          baseTx,
		TxType:               txType,
		CarbonAmount:         carbonAmount,
		TradingPrice:         big.NewInt(0),
		ExpiryTime:           time.Now().AddDate(0, 1, 0), // 1个月后过期
		TradingReason:        reason,
		ApprovalStatus:       PendingApproval,
		ThresholdCheckPassed: false,
		ComplianceScore:      0,
	}

	// 重新计算哈希
	carbonTx.updateHash()
	return carbonTx
}

// 更新交易哈希
func (ctx *CarbonTransaction) updateHash() {
	hash := sha256.Sum256(ctx.Encode())
	ctx.TxHash = hash[:]
}

// 编码碳积分交易
func (ctx *CarbonTransaction) Encode() []byte {
	var buff bytes.Buffer
	enc := gob.NewEncoder(&buff)
	err := enc.Encode(ctx)
	if err != nil {
		log.Panic(err)
	}
	return buff.Bytes()
}

// 解码碳积分交易
func DecodeCarbonTx(data []byte) *CarbonTransaction {
	var ctx CarbonTransaction
	decoder := gob.NewDecoder(bytes.NewReader(data))
	err := decoder.Decode(&ctx)
	if err != nil {
		log.Panic(err)
	}
	return &ctx
}

// 设置排放数据
func (ctx *CarbonTransaction) SetEmissionData(currentEmission, monthlyAvg, annualQuota, usedQuota *big.Int) {
	remaining := new(big.Int).Sub(annualQuota, usedQuota)

	ctx.EmissionData = &EmissionData{
		CurrentEmission:     new(big.Int).Set(currentEmission),
		MonthlyAverage:      new(big.Int).Set(monthlyAvg),
		AnnualQuota:         new(big.Int).Set(annualQuota),
		UsedQuota:           new(big.Int).Set(usedQuota),
		RemainingQuota:      remaining,
		LastMeasurementTime: time.Now(),
	}
}

// 执行自动审批
func (ctx *CarbonTransaction) PerformAutoApproval(approvalNodeID string, thresholdConfig *ThresholdConfig) {
	ctx.ApprovalNodeID = approvalNodeID
	ctx.ApprovalTime = time.Now()

	// 执行阈值检查
	violations := ctx.checkThresholds(thresholdConfig)
	ctx.ThresholdViolations = violations
	ctx.ThresholdCheckPassed = len(violations) == 0

	if ctx.ThresholdCheckPassed {
		ctx.ApprovalStatus = AutoApproved
		ctx.ComplianceScore = 100
	} else {
		ctx.ApprovalStatus = Rejected
		ctx.RejectionReason = fmt.Sprintf("违反阈值规则: %v", violations)
		score := 100 - len(violations)*20
		if score < 0 {
			score = 0
		}
		ctx.ComplianceScore = score
	}
}

// 阈值检查
func (ctx *CarbonTransaction) checkThresholds(config *ThresholdConfig) []string {
	var violations []string

	if ctx.EmissionData == nil {
		violations = append(violations, "缺少排放数据")
		return violations
	}

	// 1. 检查单笔交易额度限制
	monthlyAvg := ctx.EmissionData.MonthlyAverage
	maxAllowed := new(big.Int).Mul(monthlyAvg, big.NewInt(int64(config.SingleTxLimitPercent)))
	maxAllowed.Div(maxAllowed, big.NewInt(100))

	if ctx.CarbonAmount.Cmp(maxAllowed) > 0 {
		violations = append(violations, fmt.Sprintf("单笔交易额度超限: %s > %s",
			ctx.CarbonAmount.String(), maxAllowed.String()))
	}

	// 2. 检查余额充足性
	if ctx.EmissionData.RemainingQuota.Cmp(ctx.CarbonAmount) < 0 {
		violations = append(violations, fmt.Sprintf("余额不足: 需要 %s，可用 %s",
			ctx.CarbonAmount.String(), ctx.EmissionData.RemainingQuota.String()))
	}

	// 3. 检查市场熔断阈值（这里需要市场总量数据，简化处理）
	// 实际实现中需要从全局状态获取市场总量

	// 4. 检查积分有效期
	if time.Now().After(ctx.ExpiryTime) {
		violations = append(violations, "积分已过期")
	}

	return violations
}

// 获取交易摘要
func (ctx *CarbonTransaction) GetTransactionSummary() string {
	typeStr := map[CarbonTxType]string{
		CarbonTrade:    "碳积分交易",
		CarbonConsume:  "碳积分消费",
		CarbonAllocate: "碳积分分配",
	}

	statusStr := map[ApprovalStatus]string{
		PendingApproval: "待审批",
		Approved:        "已批准",
		Rejected:        "已拒绝",
		AutoApproved:    "自动批准",
	}

	summary := fmt.Sprintf("=== 碳积分交易摘要 ===\n")
	summary += fmt.Sprintf("交易ID: %x\n", ctx.TxHash[:8])
	summary += fmt.Sprintf("交易类型: %s\n", typeStr[ctx.TxType])
	summary += fmt.Sprintf("发送方: %s\n", ctx.Sender)
	summary += fmt.Sprintf("接收方: %s\n", ctx.Recipient)
	summary += fmt.Sprintf("交易数量: %s 吨CO2\n", ctx.CarbonAmount.String())
	summary += fmt.Sprintf("交易原因: %s\n", ctx.TradingReason)
	summary += fmt.Sprintf("审批状态: %s\n", statusStr[ctx.ApprovalStatus])
	summary += fmt.Sprintf("审批节点: %s\n", ctx.ApprovalNodeID)
	summary += fmt.Sprintf("合规评分: %d/100\n", ctx.ComplianceScore)

	if len(ctx.ThresholdViolations) > 0 {
		summary += fmt.Sprintf("违规项目: %v\n", ctx.ThresholdViolations)
	}

	if ctx.ApprovalStatus == Rejected {
		summary += fmt.Sprintf("拒绝原因: %s\n", ctx.RejectionReason)
	}

	summary += fmt.Sprintf("交易时间: %s\n", ctx.Time.Format("2006-01-02 15:04:05"))

	return summary
}

// 验证交易有效性
func (ctx *CarbonTransaction) IsValid() bool {
	// 基本验证
	if ctx.CarbonAmount == nil || ctx.CarbonAmount.Cmp(big.NewInt(0)) <= 0 {
		return false
	}

	if ctx.Sender == ctx.Recipient {
		return false
	}

	// 审批状态验证
	if ctx.ApprovalStatus != Approved && ctx.ApprovalStatus != AutoApproved {
		return false
	}

	// 阈值检查验证
	if !ctx.ThresholdCheckPassed {
		return false
	}

	// 过期时间验证
	if time.Now().After(ctx.ExpiryTime) {
		return false
	}

	return true
}

// 转换为原始交易格式（用于兼容现有系统）
func (ctx *CarbonTransaction) ToOriginalTransaction() *Transaction {
	// 将碳积分数量作为Value
	ctx.Transaction.Value = new(big.Int).Set(ctx.CarbonAmount)
	return ctx.Transaction
}
