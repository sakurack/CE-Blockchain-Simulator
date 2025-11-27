// 终端交互界面
// Terminal Interface for Carbon Credit System

package carbon_system

import (
	"blockEmulator/core"
	"bufio"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"
)

// 终端交互界面
type TerminalInterface struct {
	NodeManager   *AutoNodeManager      // 节点管理器
	Scanner       *bufio.Scanner        // 输入扫描器
	CurrentConfig *core.ThresholdConfig // 当前阈值配置
}

// 创建终端界面
func NewTerminalInterface() *TerminalInterface {
	return &TerminalInterface{
		NodeManager: NewAutoNodeManager(),
		Scanner:     bufio.NewScanner(os.Stdin),
	}
}

// 启动终端界面
func (ti *TerminalInterface) Start() error {
	ti.printWelcome()

	// 初始化节点
	if err := ti.NodeManager.InitializeNodes(); err != nil {
		return fmt.Errorf("初始化节点失败: %v", err)
	}

	// 配置阈值
	if err := ti.configureThreshold(); err != nil {
		return fmt.Errorf("配置阈值失败: %v", err)
	}

	// 启动系统节点
	if err := ti.NodeManager.StartSystemNodes(); err != nil {
		return fmt.Errorf("启动系统节点失败: %v", err)
	}

	// 进入主循环
	ti.mainLoop()

	return nil
}

// 打印欢迎信息
func (ti *TerminalInterface) printWelcome() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("           基于区块链的企业碳积分交易系统")
	fmt.Println("        Carbon Credit Trading System on Blockchain")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("系统架构：")
	fmt.Println("  - 企业节点：100个 (E001-E100)")
	fmt.Println("  - 审批节点：3个  (A001-A003) - 自动启动")
	fmt.Println("  - 监管节点：2个  (S001-S002) - 自动启动")
	fmt.Println(strings.Repeat("=", 60) + "\n")
}

// 配置阈值
func (ti *TerminalInterface) configureThreshold() error {
	fmt.Println("\n📊 阈值配置")
	core.DisplayAvailableThresholdConfigs()

	for {
		fmt.Print("\n请选择阈值配置场景 (1-8): ")
		if !ti.Scanner.Scan() {
			return fmt.Errorf("读取输入失败")
		}

		input := strings.TrimSpace(ti.Scanner.Text())
		scenarioID, err := strconv.Atoi(input)
		if err != nil || scenarioID < 1 || scenarioID > 8 {
			fmt.Println("❌ 无效输入，请输入1-8之间的数字")
			continue
		}

		config, err := core.GetThresholdConfig(scenarioID)
		if err != nil {
			fmt.Printf("❌ 获取配置失败: %v\n", err)
			continue
		}

		ti.CurrentConfig = config
		ti.NodeManager.SetThresholdConfig(config)

		fmt.Printf("\n✅ 已选择配置场景 %d: %s\n", scenarioID, core.GetScenarioName(scenarioID))
		ti.printThresholdDetails(config)
		break
	}

	return nil
}

// 打印阈值详情
func (ti *TerminalInterface) printThresholdDetails(config *core.ThresholdConfig) {
	fmt.Println("\n📋 当前阈值配置详情：")
	fmt.Printf("  - 单笔交易额度限制: %d%% (基于月平均排放量)\n", config.SingleTxLimitPercent)
	fmt.Printf("  - 日交易频率限制: %d笔/天\n", config.DailyTxFrequencyLimit)
	fmt.Printf("  - 市场熔断阈值: %d%% (基于市场总配额)\n", config.MarketHaltThresholdPercent)
	fmt.Printf("  - 积分有效期: %d天\n", config.CreditValidityDays)
}

// 主循环
func (ti *TerminalInterface) mainLoop() {
	fmt.Println("\n🚀 系统启动完成，可以开始进行交易！")
	ti.printHelp()

	for {
		fmt.Print("\n>>> ")
		if !ti.Scanner.Scan() {
			break
		}

		command := strings.TrimSpace(ti.Scanner.Text())
		if command == "" {
			continue
		}

		if err := ti.handleCommand(command); err != nil {
			fmt.Printf("❌ 命令执行失败: %v\n", err)
		}
	}
}

// 处理命令
func (ti *TerminalInterface) handleCommand(command string) error {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return nil
	}

	switch strings.ToLower(parts[0]) {
	case "help", "h":
		ti.printHelp()

	case "status", "s":
		ti.printSystemStatus()

	case "nodes", "n":
		ti.printNodeInfo()

	case "trade", "t":
		return ti.handleTradeCommand(parts[1:])

	case "query", "q":
		return ti.handleQueryCommand(parts[1:])

	case "config", "c":
		return ti.reconfigureThreshold()

	case "exit", "quit":
		fmt.Println("正在关闭系统...")
		ti.NodeManager.Cleanup()
		os.Exit(0)

	default:
		fmt.Printf("❌ 未知命令: %s，输入 'help' 查看帮助\n", parts[0])
	}

	return nil
}

// 打印帮助信息
func (ti *TerminalInterface) printHelp() {
	fmt.Println("\n📚 可用命令：")
	fmt.Println("  help/h       - 显示此帮助信息")
	fmt.Println("  status/s     - 显示系统状态")
	fmt.Println("  nodes/n      - 显示节点信息")
	fmt.Println("  trade/t      - 发起碳积分交易")
	fmt.Println("    格式: trade <发送方ID> <接收方ID> <数量> [原因]")
	fmt.Println("    例如: trade E001 E002 100 设备升级减排")
	fmt.Println("  query/q      - 查询碳积分信息")
	fmt.Println("    格式: query <节点ID|all>")
	fmt.Println("    例如: query E001 或 query all")
	fmt.Println("  config/c     - 重新配置阈值")
	fmt.Println("  exit/quit    - 退出系统")
}

// 打印系统状态
func (ti *TerminalInterface) printSystemStatus() {
	status := ti.NodeManager.GetSystemStatus()

	fmt.Println("\n🖥️  系统状态：")
	fmt.Printf("  系统运行状态: %v\n", status["system_running"])
	fmt.Printf("  企业节点总数: %d\n", status["total_enterprise"])
	fmt.Printf("  审批节点总数: %d (运行中: %d)\n", status["total_approval"], status["running_approval"])
	fmt.Printf("  监管节点总数: %d (运行中: %d)\n", status["total_supervisor"], status["running_supervisor"])

	if ti.CurrentConfig != nil {
		fmt.Printf("  当前阈值场景: %d - %s\n", ti.CurrentConfig.ScenarioID, core.GetScenarioName(ti.CurrentConfig.ScenarioID))
	}
}

// 打印节点信息
func (ti *TerminalInterface) printNodeInfo() {
	fmt.Println("\n🏢 企业节点信息 (前10个)：")
	fmt.Printf("%-6s %-12s %-8s %-12s %-12s\n", "节点ID", "企业名称", "规模", "年度配额", "当前余额")
	fmt.Println(strings.Repeat("-", 60))

	count := 0
	for nodeID, nodeInfo := range ti.NodeManager.EnterpriseNodes {
		if count >= 10 {
			break
		}

		scaleStr := map[core.EnterpriseScale]string{
			core.LargeEnterprise:  "大型",
			core.MediumEnterprise: "中型",
			core.SmallEnterprise:  "小型",
		}

		fmt.Printf("%-6s %-12s %-8s %-12s %-12s\n",
			nodeID,
			nodeInfo.NodeName,
			scaleStr[nodeInfo.EnterpriseScale],
			nodeInfo.AnnualQuota.String(),
			nodeInfo.CurrentBalance.String())
		count++
	}

	if len(ti.NodeManager.EnterpriseNodes) > 10 {
		fmt.Printf("... (还有 %d 个企业节点)\n", len(ti.NodeManager.EnterpriseNodes)-10)
	}
}

// 处理交易命令
func (ti *TerminalInterface) handleTradeCommand(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("交易命令格式: trade <发送方ID> <接收方ID> <数量> [原因]")
	}

	senderID := strings.ToUpper(args[0])
	recipientID := strings.ToUpper(args[1])
	amountStr := args[2]
	reason := "碳积分交易"

	if len(args) > 3 {
		reason = strings.Join(args[3:], " ")
	}

	// 验证节点ID
	if !ti.isValidEnterpriseNode(senderID) {
		return fmt.Errorf("无效的发送方节点ID: %s", senderID)
	}

	if !ti.isValidEnterpriseNode(recipientID) {
		return fmt.Errorf("无效的接收方节点ID: %s", recipientID)
	}

	if senderID == recipientID {
		return fmt.Errorf("发送方和接收方不能相同")
	}

	// 解析数量
	amount, err := strconv.ParseInt(amountStr, 10, 64)
	if err != nil || amount <= 0 {
		return fmt.Errorf("无效的交易数量: %s", amountStr)
	}

	carbonAmount := big.NewInt(amount)

	// 执行交易
	return ti.executeTransaction(senderID, recipientID, carbonAmount, reason)
}

// 执行交易
func (ti *TerminalInterface) executeTransaction(senderID, recipientID string, amount *big.Int, reason string) error {
	fmt.Printf("\n🔄 正在处理交易...\n")
	fmt.Printf("  发送方: %s\n", senderID)
	fmt.Printf("  接收方: %s\n", recipientID)
	fmt.Printf("  数量: %s 吨CO2\n", amount.String())
	fmt.Printf("  原因: %s\n", reason)

	// 1. 验证发送方余额
	senderNode, err := ti.NodeManager.GetEnterpriseNode(senderID)
	if err != nil {
		return err
	}

	if senderNode.CurrentBalance.Cmp(amount) < 0 {
		return fmt.Errorf("余额不足：需要 %s，可用 %s", amount.String(), senderNode.CurrentBalance.String())
	}

	// 2. 创建碳积分交易
	carbonTx := core.NewCarbonTransaction(senderID, recipientID, amount, core.CarbonTrade, reason)

	// 3. 设置排放数据
	monthlyAvg := new(big.Int).Div(senderNode.AnnualQuota, big.NewInt(12))
	usedQuota := new(big.Int).Sub(senderNode.AnnualQuota, senderNode.CurrentBalance)
	carbonTx.SetEmissionData(amount, monthlyAvg, senderNode.AnnualQuota, usedQuota)

	// 4. 自动审批
	approvalNodeID := "A001" // 简化：总是由第一个审批节点处理
	carbonTx.PerformAutoApproval(approvalNodeID, ti.CurrentConfig)

	// 5. 显示审批结果
	fmt.Printf("\n📋 自动审批结果：\n")
	fmt.Printf("  审批节点: %s\n", carbonTx.ApprovalNodeID)
	fmt.Printf("  审批状态: %s\n", ti.getApprovalStatusString(carbonTx.ApprovalStatus))
	fmt.Printf("  合规评分: %d/100\n", carbonTx.ComplianceScore)

	if len(carbonTx.ThresholdViolations) > 0 {
		fmt.Printf("  违规项目: %v\n", carbonTx.ThresholdViolations)
	}

	if carbonTx.ApprovalStatus == core.Rejected {
		fmt.Printf("  拒绝原因: %s\n", carbonTx.RejectionReason)
		return fmt.Errorf("交易被拒绝")
	}

	// 6. 模拟共识过程
	fmt.Printf("\n⚙️ 正在进行PBFT共识...\n")
	time.Sleep(2 * time.Second) // 模拟共识时间

	// 7. 更新余额
	senderNode.CurrentBalance.Sub(senderNode.CurrentBalance, amount)
	recipientNode, _ := ti.NodeManager.GetEnterpriseNode(recipientID)
	recipientNode.CurrentBalance.Add(recipientNode.CurrentBalance, amount)

	// 8. 显示交易完成
	fmt.Printf("✅ 交易成功完成！\n")
	// 安全地显示交易哈希
	var hashDisplay []byte
	if len(carbonTx.TxHash) >= 8 {
		hashDisplay = carbonTx.TxHash[:8]
	} else {
		hashDisplay = carbonTx.TxHash
	}
	fmt.Printf("  交易哈希: %x\n", hashDisplay)
	fmt.Printf("  区块时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("  %s 余额: %s 吨CO2\n", senderID, senderNode.CurrentBalance.String())
	fmt.Printf("  %s 余额: %s 吨CO2\n", recipientID, recipientNode.CurrentBalance.String())

	return nil
}

// 处理查询命令
func (ti *TerminalInterface) handleQueryCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("查询命令格式: query <节点ID|all>")
	}

	target := strings.ToUpper(args[0])

	if target == "ALL" {
		ti.printAllNodesBalance()
	} else {
		return ti.printNodeBalance(target)
	}

	return nil
}

// 打印所有节点余额
func (ti *TerminalInterface) printAllNodesBalance() {
	fmt.Println("\n💰 所有企业节点碳积分余额：")
	fmt.Printf("%-6s %-12s %-8s %-12s %-12s %-10s\n", "节点ID", "企业名称", "规模", "年度配额", "当前余额", "使用率")
	fmt.Println(strings.Repeat("-", 80))

	var totalQuota, totalBalance big.Int

	for nodeID, nodeInfo := range ti.NodeManager.EnterpriseNodes {
		scaleStr := map[core.EnterpriseScale]string{
			core.LargeEnterprise:  "大型",
			core.MediumEnterprise: "中型",
			core.SmallEnterprise:  "小型",
		}

		usageRate := float64(nodeInfo.AnnualQuota.Int64()-nodeInfo.CurrentBalance.Int64()) / float64(nodeInfo.AnnualQuota.Int64()) * 100

		fmt.Printf("%-6s %-12s %-8s %-12s %-12s %.1f%%\n",
			nodeID,
			nodeInfo.NodeName,
			scaleStr[nodeInfo.EnterpriseScale],
			nodeInfo.AnnualQuota.String(),
			nodeInfo.CurrentBalance.String(),
			usageRate)

		totalQuota.Add(&totalQuota, nodeInfo.AnnualQuota)
		totalBalance.Add(&totalBalance, nodeInfo.CurrentBalance)
	}

	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("总计: 配额 %s，余额 %s\n", totalQuota.String(), totalBalance.String())
}

// 打印单个节点余额
func (ti *TerminalInterface) printNodeBalance(nodeID string) error {
	if !ti.isValidEnterpriseNode(nodeID) {
		return fmt.Errorf("无效的节点ID: %s", nodeID)
	}

	nodeInfo, err := ti.NodeManager.GetEnterpriseNode(nodeID)
	if err != nil {
		return err
	}

	usedQuota := new(big.Int).Sub(nodeInfo.AnnualQuota, nodeInfo.CurrentBalance)
	usageRate := float64(usedQuota.Int64()) / float64(nodeInfo.AnnualQuota.Int64()) * 100

	fmt.Printf("\n💰 节点 %s 详细信息：\n", nodeID)
	fmt.Printf("  企业名称: %s\n", nodeInfo.NodeName)
	fmt.Printf("  年度配额: %s 吨CO2\n", nodeInfo.AnnualQuota.String())
	fmt.Printf("  当前余额: %s 吨CO2\n", nodeInfo.CurrentBalance.String())
	fmt.Printf("  已使用: %s 吨CO2\n", usedQuota.String())
	fmt.Printf("  使用率: %.1f%%\n", usageRate)

	return nil
}

// 重新配置阈值
func (ti *TerminalInterface) reconfigureThreshold() error {
	fmt.Println("\n🔧 重新配置阈值...")
	return ti.configureThreshold()
}

// 验证是否为有效的企业节点
func (ti *TerminalInterface) isValidEnterpriseNode(nodeID string) bool {
	_, exists := ti.NodeManager.EnterpriseNodes[nodeID]
	return exists
}

// 获取审批状态字符串
func (ti *TerminalInterface) getApprovalStatusString(status core.ApprovalStatus) string {
	switch status {
	case core.PendingApproval:
		return "待审批"
	case core.Approved:
		return "已批准"
	case core.Rejected:
		return "已拒绝"
	case core.AutoApproved:
		return "自动批准"
	default:
		return "未知状态"
	}
}
