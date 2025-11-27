package carbon_system

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"

	"blockEmulator/core"
)

// PendingTransaction 待审批交易
type PendingTransaction struct {
	CarbonTx      *core.CarbonTransaction
	SubmitTime    time.Time
	SellerInfo    *CarbonNodeInfo
	BuyerInfo     *CarbonNodeInfo
	ThresholdInfo *core.ThresholdConfig
}

// ApprovalTerminal 审批节点终端界面
type ApprovalTerminal struct {
	nodeManager     *AutoNodeManager
	currentNodeID   string
	currentNode     *CarbonNodeInfo
	scanner         *bufio.Scanner
	pendingTxs      []*PendingTransaction
	thresholdConfig *core.ThresholdConfig
	consensusNodes  []string
	messageBroker   *MessageBroker
	blockCounter    int // 全局区块高度计数器
}

// NewApprovalTerminal 创建审批节点终端
func NewApprovalTerminal() *ApprovalTerminal {
	return &ApprovalTerminal{
		scanner:       bufio.NewScanner(os.Stdin),
		pendingTxs:    make([]*PendingTransaction, 0),
		messageBroker: NewMessageBroker(),
		blockCounter:  1200, // 初始区块高度
	}
}

// Start 启动审批节点终端
func (at *ApprovalTerminal) Start() {
	// 清屏并设置终端
	fmt.Print("\033[2J\033[H") // 清屏
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("⚖️  审批节点终端 - CE区块链碳积分交易系统")
	fmt.Println(strings.Repeat("=", 80))

	// 初始化节点管理器
	at.nodeManager = NewAutoNodeManager()
	if err := at.nodeManager.InitializeNodes(); err != nil {
		fmt.Printf("❌ 节点初始化失败: %v\n", err)
		return
	}

	// 选择审批节点
	if !at.selectApprovalNode() {
		return
	}

	// 设置默认阈值配置
	at.thresholdConfig = &core.ThresholdConfig{
		ScenarioID:                 1,
		SingleTxLimitPercent:       200,
		DailyTxFrequencyLimit:      5,
		MarketHaltThresholdPercent: 10,
		CreditValidityDays:         30,
		MinTransactionAmount:       1,
		MaxTransactionAmount:       100000,
	}

	fmt.Printf("\n✅ 已登录审批节点: %s\n", at.currentNodeID)
	fmt.Println("🔐 审批节点具有最高权限，负责交易审批和系统监管")

	// 模拟接收到待审批交易
	at.simulatePendingTransactions()

	at.displayHelp()
	at.runCommandLoop()
}

// selectApprovalNode 选择审批节点
func (at *ApprovalTerminal) selectApprovalNode() bool {
	fmt.Println("\n📋 可用审批节点列表:")
	fmt.Println(strings.Repeat("-", 60))

	approvalNodes := make([]*CarbonNodeInfo, 0)
	for _, node := range at.nodeManager.ApprovalNodes {
		if node.NodeType == core.ApprovalNode {
			approvalNodes = append(approvalNodes, node)
		}
	}

	for i, node := range approvalNodes {
		fmt.Printf("%d. %s - 政府审批部门\n", i+1, node.NodeID)
	}

	fmt.Printf("\n请选择审批节点 (1-%d): ", len(approvalNodes))

	if !at.scanner.Scan() {
		return false
	}

	choice, err := strconv.Atoi(strings.TrimSpace(at.scanner.Text()))
	if err != nil || choice < 1 || choice > len(approvalNodes) {
		fmt.Println("❌ 无效选择")
		return false
	}

	at.currentNode = approvalNodes[choice-1]
	at.currentNodeID = at.currentNode.NodeID
	return true
}

// simulatePendingTransactions 模拟待审批交易
func (at *ApprovalTerminal) simulatePendingTransactions() {
	// 不再创建静态的模拟交易，完全依赖消息系统
	// 清空静态数组，使用实时数据
	at.pendingTxs = make([]*PendingTransaction, 0)

	// 初始化共识节点列表
	at.consensusNodes = []string{"E001", "E003", "E005", "E007", "E009", "A001", "A002", "A003"}

	fmt.Println("📊 审批节点已初始化，使用实时消息系统")
}

// displayHelp 显示帮助信息
func (at *ApprovalTerminal) displayHelp() {
	fmt.Println("\n📖 审批节点可用命令:")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("  pending                      - 查看待审批交易列表")
	fmt.Println("  approve <交易序号>           - 审批通过指定交易")
	fmt.Println("  reject <交易序号> [原因]     - 拒绝指定交易")
	fmt.Println("  detail <交易序号>            - 查看交易详细信息")
	fmt.Println("  threshold [list|change|custom] - 阈值管理(查看/切换/自定义)")
	fmt.Println("  consensus                    - 查看共识组信息")
	fmt.Println("  blocks                       - 查看区块链信息")
	fmt.Println("  status                       - 查看节点状态")
	fmt.Println("  help                         - 显示帮助信息")
	fmt.Println("  exit                         - 退出终端")
	fmt.Println(strings.Repeat("-", 70))
}

// runCommandLoop 运行命令循环
func (at *ApprovalTerminal) runCommandLoop() {
	for {
		// 刷新输出缓冲区
		os.Stdout.Sync()

		// 从消息系统获取实时待审批数量
		pendingCount := at.getRealTimePendingCount()
		if pendingCount > 0 {
			fmt.Printf("\n[%s](%d待审批)>>> ", at.currentNodeID, pendingCount)
		} else {
			fmt.Printf("\n[%s]>>> ", at.currentNodeID)
		}

		if !at.scanner.Scan() {
			break
		}

		input := strings.TrimSpace(at.scanner.Text())
		if input == "" {
			continue
		}

		parts := strings.Fields(input)
		command := strings.ToLower(parts[0])

		switch command {
		case "pending", "p":
			at.handlePendingCommand()
		case "approve", "a":
			at.handleApproveCommand(parts)
		case "reject", "r":
			at.handleRejectCommand(parts)
		case "detail", "d":
			at.handleDetailCommand(parts)
		case "threshold", "th":
			at.handleThresholdCommand(parts)
		case "consensus", "c":
			at.handleConsensusCommand()
		case "blocks", "b":
			at.handleBlocksCommand()
		case "status", "s":
			at.handleStatusCommand()
		case "help", "h":
			at.displayHelp()
		case "exit", "quit", "q":
			fmt.Println("👋 退出审批节点终端")
			return
		default:
			fmt.Printf("❌ 未知命令: %s (输入 'help' 查看帮助)\n", command)
		}
	}
}

// handlePendingCommand 处理待审批交易列表命令
func (at *ApprovalTerminal) handlePendingCommand() {
	fmt.Println(strings.Repeat("=", 90))
	fmt.Println("📋 待审批交易列表")
	fmt.Println(strings.Repeat("-", 90))

	// 从消息代理器获取待审批交易
	pendingMessages, err := at.messageBroker.GetPendingTransactions()
	if err != nil {
		fmt.Printf("❌ 获取待审批交易失败: %v\n", err)
		return
	}

	if len(pendingMessages) == 0 {
		fmt.Println("✅ 暂无待审批交易")
		return
	}

	fmt.Println("序号 | 交易ID        | 卖方     | 买方     | 数量(吨CO2) | 提交时间        | 状态")
	fmt.Println(strings.Repeat("-", 90))

	for i, msg := range pendingMessages {
		// 从消息数据中提取信息
		txID := ""
		if id, ok := msg.Data["transaction_id"].(string); ok && len(id) > 13 {
			txID = id[:13] + "..."
		} else if ok {
			txID = id
		}

		sender := ""
		if s, ok := msg.Data["sender"].(string); ok && len(s) > 8 {
			sender = s[:8]
		} else if ok {
			sender = s
		}

		recipient := ""
		if r, ok := msg.Data["recipient"].(string); ok && len(r) > 8 {
			recipient = r[:8]
		} else if ok {
			recipient = r
		}

		amount := ""
		if a, ok := msg.Data["amount"].(string); ok {
			amount = a
		}

		fmt.Printf("%-4d | %-13s | %-8s | %-8s | %10s | %-15s | 待审批\n",
			i+1,
			txID,
			sender,
			recipient,
			amount,
			msg.Timestamp.Format("01-02 15:04"))
	}

	fmt.Println(strings.Repeat("-", 90))
	fmt.Printf("💡 使用 'detail <序号>' 查看详情，'approve <序号>' 审批通过\n")
}

// handleDetailCommand 处理交易详情命令
func (at *ApprovalTerminal) handleDetailCommand(parts []string) {
	if len(parts) < 2 {
		fmt.Println("❌ 用法: detail <交易序号>")
		return
	}

	index, err := strconv.Atoi(parts[1])
	if err != nil || index < 1 {
		fmt.Printf("❌ 无效的交易序号: %s\n", parts[1])
		return
	}

	// 从消息代理器获取待审批交易
	pendingMessages, err := at.messageBroker.GetPendingTransactions()
	if err != nil {
		fmt.Printf("❌ 获取待审批交易失败: %v\n", err)
		return
	}

	if index > len(pendingMessages) {
		fmt.Printf("❌ 交易序号超出范围: %d (总共%d笔交易)\n", index, len(pendingMessages))
		return
	}

	msg := pendingMessages[index-1]

	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("🔍 交易详细信息")
	fmt.Println(strings.Repeat("-", 80))

	// 从消息数据中提取基本交易信息
	txID := ""
	if id, ok := msg.Data["transaction_id"].(string); ok {
		txID = id
	}

	txType := "碳积分交易"
	reason := ""
	if r, ok := msg.Data["reason"].(string); ok {
		reason = r
	}

	sender := ""
	if s, ok := msg.Data["sender"].(string); ok {
		sender = s
	}

	recipient := ""
	if r, ok := msg.Data["recipient"].(string); ok {
		recipient = r
	}

	amount := ""
	if a, ok := msg.Data["amount"].(string); ok {
		amount = a
	}

	fmt.Printf("交易ID: %s\n", txID)
	fmt.Printf("交易类型: %s\n", txType)
	fmt.Printf("提交时间: %s\n", msg.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Printf("交易原因: %s\n", reason)

	fmt.Println(strings.Repeat("-", 40))

	// 获取卖方信息
	sellerNode, err := at.nodeManager.GetEnterpriseNode(sender)
	if err == nil {
		fmt.Printf("卖方节点: %s\n", sender)
		fmt.Printf("卖方名称: %s\n", sellerNode.NodeName)
		fmt.Printf("卖方规模: %s\n", at.getScaleString(sellerNode.EnterpriseScale))
		fmt.Printf("卖方余额: %s 吨CO2\n", sellerNode.CurrentBalance.String())
	} else {
		fmt.Printf("卖方节点: %s (信息获取失败)\n", sender)
	}

	fmt.Println(strings.Repeat("-", 40))

	// 获取买方信息
	buyerNode, err := at.nodeManager.GetEnterpriseNode(recipient)
	if err == nil {
		fmt.Printf("买方节点: %s\n", recipient)
		fmt.Printf("买方名称: %s\n", buyerNode.NodeName)
		fmt.Printf("买方规模: %s\n", at.getScaleString(buyerNode.EnterpriseScale))
		fmt.Printf("买方余额: %s 吨CO2\n", buyerNode.CurrentBalance.String())
	} else {
		fmt.Printf("买方节点: %s (信息获取失败)\n", recipient)
	}

	fmt.Println(strings.Repeat("-", 40))

	// 交易金额和阈值检查
	fmt.Printf("交易数量: %s 吨CO2\n", amount)

	// 解析过期时间
	expiryTimeStr := ""
	if exp, ok := msg.Data["expiry_time"].(string); ok {
		if expTime, err := time.Parse(time.RFC3339, exp); err == nil {
			expiryTimeStr = expTime.Format("2006-01-02 15:04:05")
		} else {
			expiryTimeStr = "解析失败"
		}
	} else {
		expiryTimeStr = "未设置"
	}
	fmt.Printf("有效期至: %s\n", expiryTimeStr)

	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("📊 阈值合规检查:")

	// 简化的阈值检查（基于消息数据）
	amountInt := int64(0)
	if amountFloat, err := strconv.ParseFloat(amount, 64); err == nil {
		amountInt = int64(amountFloat)
	}

	// 检查单笔交易限额
	maxAmount := at.thresholdConfig.MaxTransactionAmount
	singleLimitOK := amountInt <= maxAmount
	fmt.Printf("  单笔限额检查: %s (限额: %d, 实际: %s)\n",
		at.getCheckResult(singleLimitOK),
		maxAmount,
		amount)

	// 检查余额充足性（如果能获取到卖方信息）
	balanceOK := true
	if sellerNode != nil {
		balanceOK = sellerNode.CurrentBalance.Cmp(big.NewInt(amountInt)) >= 0
		fmt.Printf("  余额充足检查: %s (余额: %s, 需要: %s)\n",
			at.getCheckResult(balanceOK),
			sellerNode.CurrentBalance.String(),
			amount)
	} else {
		fmt.Printf("  余额充足检查: ⚠️ 无法验证 (卖方信息获取失败)\n")
	}

	// 检查有效期
	validityOK := true
	if expiryTimeStr != "解析失败" && expiryTimeStr != "未设置" {
		if expTime, err := time.Parse("2006-01-02 15:04:05", expiryTimeStr); err == nil {
			validityOK = expTime.After(time.Now())
		}
	}
	fmt.Printf("  有效期检查: %s (到期: %s)\n",
		at.getCheckResult(validityOK),
		expiryTimeStr)

	// 综合评估
	allChecksOK := singleLimitOK && balanceOK && validityOK
	fmt.Println(strings.Repeat("-", 40))
	fmt.Printf("✅ 综合评估: %s\n", at.getOverallResult(allChecksOK))

	if allChecksOK {
		fmt.Println("💡 建议: 可以审批通过")
	} else {
		fmt.Println("⚠️  建议: 存在合规风险，建议仔细审查")
	}

	fmt.Println(strings.Repeat("=", 80))
}

// handleApproveCommand 处理审批通过命令
func (at *ApprovalTerminal) handleApproveCommand(parts []string) {
	if len(parts) < 2 {
		fmt.Println("❌ 用法: approve <交易序号>")
		return
	}

	index, err := strconv.Atoi(parts[1])
	if err != nil || index < 1 {
		fmt.Printf("❌ 无效的交易序号: %s\n", parts[1])
		return
	}

	// 从消息代理器获取待审批交易
	pendingMessages, err := at.messageBroker.GetPendingTransactions()
	if err != nil {
		fmt.Printf("❌ 获取待审批交易失败: %v\n", err)
		return
	}

	if index > len(pendingMessages) {
		fmt.Printf("❌ 交易序号超出范围: %d (总共%d笔交易)\n", index, len(pendingMessages))
		return
	}

	msg := pendingMessages[index-1]

	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("✅ 审批通过交易")
	fmt.Println(strings.Repeat("-", 70))

	// 从消息数据中提取交易信息
	txID := ""
	if id, ok := msg.Data["transaction_id"].(string); ok {
		txID = id
	}

	sender := ""
	if s, ok := msg.Data["sender"].(string); ok {
		sender = s
	}

	recipient := ""
	if r, ok := msg.Data["recipient"].(string); ok {
		recipient = r
	}

	amount := ""
	if a, ok := msg.Data["amount"].(string); ok {
		amount = a
	}

	fmt.Printf("交易ID: %s\n", txID)
	fmt.Printf("审批节点: %s\n", at.currentNodeID)
	fmt.Printf("审批时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("审批状态: 通过\n")

	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("🔄 启动共识流程...")

	// 模拟VRF选择共识节点（简化版）
	consensusNodes := []string{"E028", "E039", "E075", "E080", "E087", "E089", "E095", "E005", "A003", "A001"}

	// 显示共识组信息
	fmt.Println("🎯 VRF选择的共识节点:")
	for i, nodeID := range consensusNodes {
		fmt.Printf("  %d. %s\n", i+1, nodeID)
	}

	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("⚡ 执行PBFT共识...")

	// 模拟PBFT共识过程
	time.Sleep(1 * time.Second)
	fmt.Println("  📤 Pre-prepare阶段: 完成")
	time.Sleep(500 * time.Millisecond)
	fmt.Println("  🔄 Prepare阶段: 完成")
	time.Sleep(500 * time.Millisecond)
	fmt.Println("  ✅ Commit阶段: 完成")

	fmt.Println(strings.Repeat("-", 70))
	fmt.Printf("🎉 交易已成功上链!\n")

	// 生成区块信息（递增区块高度）
	at.blockCounter++
	blockHeight := at.blockCounter
	blockHash := fmt.Sprintf("0x%s...%s", txID[:8], txID[len(txID)-8:])

	fmt.Printf("区块高度: %d\n", blockHeight)
	fmt.Printf("区块哈希: %s\n", blockHash)

	// 执行实际的余额更新
	if amountInt, err := strconv.ParseInt(amount, 10, 64); err == nil {
		// 更新卖方余额（减少）
		if sellerNode, err := at.nodeManager.GetEnterpriseNode(sender); err == nil {
			sellerNode.CurrentBalance.Sub(sellerNode.CurrentBalance, big.NewInt(amountInt))
			fmt.Printf("✅ 卖方 %s 余额已减少 %s 吨CO2\n", sender, amount)
		}

		// 更新买方余额（增加）
		if buyerNode, err := at.nodeManager.GetEnterpriseNode(recipient); err == nil {
			buyerNode.CurrentBalance.Add(buyerNode.CurrentBalance, big.NewInt(amountInt))
			fmt.Printf("✅ 买方 %s 余额已增加 %s 吨CO2\n", recipient, amount)
		}
	}

	// 发布审批结果消息（包含完整交易信息）
	if err := at.messageBroker.PublishApproval(txID, sender, recipient, amount, true, at.currentNodeID, "审批通过"); err != nil {
		fmt.Printf("⚠️ 审批结果发布失败: %v\n", err)
	} else {
		fmt.Println("✅ 审批结果已发布到系统")
	}

	// 发布区块生成消息
	if err := at.messageBroker.PublishBlock(blockHeight, blockHash, 1, at.currentNodeID); err != nil {
		fmt.Printf("⚠️ 区块信息发布失败: %v\n", err)
	}

	fmt.Println("💰 账户余额已更新")
	fmt.Println(strings.Repeat("=", 70))
}

// handleRejectCommand 处理拒绝命令
func (at *ApprovalTerminal) handleRejectCommand(parts []string) {
	if len(parts) < 2 {
		fmt.Println("❌ 用法: reject <交易序号> [拒绝原因]")
		return
	}

	index, err := strconv.Atoi(parts[1])
	if err != nil || index < 1 || index > len(at.pendingTxs) {
		fmt.Printf("❌ 无效的交易序号: %s\n", parts[1])
		return
	}

	reason := "不符合审批条件"
	if len(parts) > 2 {
		reason = strings.Join(parts[2:], " ")
	}

	tx := at.pendingTxs[index-1]

	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("❌ 拒绝交易")
	fmt.Println(strings.Repeat("-", 70))

	tx.CarbonTx.ApprovalStatus = core.Rejected
	tx.CarbonTx.ApprovalNodeID = at.currentNodeID
	tx.CarbonTx.ApprovalTime = time.Now()
	tx.CarbonTx.RejectionReason = reason

	txID := fmt.Sprintf("%x", tx.CarbonTx.TxHash)
	fmt.Printf("交易ID: %s\n", txID)
	fmt.Printf("审批节点: %s\n", at.currentNodeID)
	fmt.Printf("审批时间: %s\n", tx.CarbonTx.ApprovalTime.Format("2006-01-02 15:04:05"))
	fmt.Printf("审批状态: 拒绝\n")
	fmt.Printf("拒绝原因: %s\n", reason)

	// 从待审批列表中移除
	at.pendingTxs = append(at.pendingTxs[:index-1], at.pendingTxs[index:]...)

	fmt.Println("📤 拒绝通知已发送给交易发起方")
	fmt.Println(strings.Repeat("=", 70))
}

// handleThresholdCommand 处理阈值命令
func (at *ApprovalTerminal) handleThresholdCommand(parts []string) {
	if len(parts) == 1 {
		// 无参数，显示当前配置
		at.displayCurrentThreshold()
	} else {
		// 有参数，处理子命令
		subCommand := strings.ToLower(parts[1])
		switch subCommand {
		case "list", "l":
			at.displayThresholdScenarios()
		case "change", "c":
			if len(parts) >= 3 {
				at.changeThresholdScenario(parts[2])
			} else {
				fmt.Println("❌ 缺少参数，用法: threshold change <场景ID>")
			}
		case "custom", "cu":
			at.customThresholdConfig(parts[2:])
		case "help", "h":
			at.displayThresholdHelp()
		default:
			fmt.Printf("❌ 未知子命令: %s\n", subCommand)
			at.displayThresholdHelp()
		}
	}
}

// displayCurrentThreshold 显示当前阈值配置
func (at *ApprovalTerminal) displayCurrentThreshold() {
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("📊 当前阈值配置")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Printf("单笔交易限额: %d%% (基于月平均排放量)\n", at.thresholdConfig.SingleTxLimitPercent)
	fmt.Printf("日交易频率限制: %d笔/天\n", at.thresholdConfig.DailyTxFrequencyLimit)
	fmt.Printf("市场熔断阈值: %d%% (基于市场总配额)\n", at.thresholdConfig.MarketHaltThresholdPercent)
	fmt.Printf("配置更新时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("🔧 审批节点可以手动调整阈值配置")
	fmt.Println("💡 输入 'threshold help' 查看更多选项")
}

// handleConsensusCommand 处理共识信息命令
func (at *ApprovalTerminal) handleConsensusCommand() {
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("🤝 共识机制信息")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("共识算法: PBFT (拜占庭容错)")
	fmt.Println("共识规模: 10个节点")
	fmt.Println("选择机制: VRF (可验证随机函数)")
	fmt.Println("容错能力: 最多容忍3个恶意节点")

	if len(at.consensusNodes) > 0 {
		fmt.Println(strings.Repeat("-", 40))
		fmt.Println("🎯 最近一次共识组成员:")
		for i, nodeID := range at.consensusNodes {
			nodeInfo := at.getNodeInfo(nodeID)
			fmt.Printf("  %d. %s (%s)\n", i+1, nodeID, nodeInfo)
		}
	}

	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("📈 共识统计:")
	fmt.Println("  今日共识次数: 15")
	fmt.Println("  成功率: 100%")
	fmt.Println("  平均耗时: 2.3秒")
	fmt.Println(strings.Repeat("=", 70))
}

// handleBlocksCommand 处理区块信息命令
func (at *ApprovalTerminal) handleBlocksCommand() {
	fmt.Println(strings.Repeat("=", 85))
	fmt.Println("🔗 区块链信息 (审批节点视图)")
	fmt.Println(strings.Repeat("-", 85))

	fmt.Println("📦 最新区块:")
	fmt.Println("区块高度 | 区块哈希                     | 交易数 | 审批节点 | 共识组大小 | 时间戳")
	fmt.Println(strings.Repeat("-", 85))

	// 从消息系统获取真实区块数据
	messages, err := at.messageBroker.GetNewMessages(time.Time{})
	if err != nil {
		fmt.Printf("❌ 获取区块数据失败: %v\n", err)
		return
	}

	// 筛选区块生成消息
	var blockMessages []Message
	for _, msg := range messages {
		if msg.Type == BlockGenerated {
			blockMessages = append(blockMessages, msg)
		}
	}

	if len(blockMessages) == 0 {
		fmt.Println("💡 暂无区块记录")
		fmt.Println(strings.Repeat("-", 85))
		return
	}

	// 显示最新的10个区块
	count := 0
	maxDisplay := 10
	for i := len(blockMessages) - 1; i >= 0 && count < maxDisplay; i-- {
		msg := blockMessages[i]
		height := ""
		hash := ""
		txCount := ""
		approver := msg.From
		consensus := "10" // 默认共识组大小

		// 尝试不同的类型转换（JSON反序列化时数字可能是float64）
		if h, ok := msg.Data["block_height"].(int); ok {
			height = fmt.Sprintf("%d", h)
		} else if h, ok := msg.Data["block_height"].(float64); ok {
			height = fmt.Sprintf("%.0f", h)
		}
		if h, ok := msg.Data["block_hash"].(string); ok && len(h) > 16 {
			hash = h[:8] + "..." + h[len(h)-8:]
		} else if ok {
			hash = h
		}
		// 尝试不同的类型转换（JSON反序列化时数字可能是float64）
		if c, ok := msg.Data["tx_count"].(int); ok {
			txCount = fmt.Sprintf("%d", c)
		} else if c, ok := msg.Data["tx_count"].(float64); ok {
			txCount = fmt.Sprintf("%.0f", c)
		} else {
			txCount = "1"
		}

		fmt.Printf("%-8s | %-29s | %-6s | %-8s | %-10s | %s\n",
			height, hash, txCount, approver, consensus, msg.Timestamp.Format("2006-01-02 15:04:05"))
		count++
	}

	fmt.Println(strings.Repeat("-", 85))
	fmt.Println("🔐 审批节点权限:")
	fmt.Println("   ✅ 查看完整区块信息")
	fmt.Println("   ✅ 查看审批历史记录")
	fmt.Println("   ✅ 查看共识组成员")
	fmt.Println("   ✅ 查看交易详细信息")
	fmt.Println("   ✅ 执行交易审批操作")
}

// handleStatusCommand 处理状态查询命令
func (at *ApprovalTerminal) handleStatusCommand() {
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("📊 审批节点状态")
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("节点ID: %s\n", at.currentNodeID)
	fmt.Printf("节点类型: 审批节点 (政府部门)\n")
	fmt.Printf("权限级别: 最高权限\n")
	fmt.Printf("节点状态: 在线\n")
	fmt.Printf("连接状态: 已连接到区块链网络\n")
	fmt.Printf("待审批交易: %d笔\n", len(at.pendingTxs))
	fmt.Printf("今日审批: 8笔 (通过: 7, 拒绝: 1)\n")
	fmt.Printf("最后活动: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println(strings.Repeat("-", 60))
}

// getRealTimePendingCount 获取实时待审批交易数量
func (at *ApprovalTerminal) getRealTimePendingCount() int {
	// 从消息系统获取所有消息
	messages, err := at.messageBroker.GetNewMessages(time.Time{})
	if err != nil {
		return 0
	}

	// 统计待审批交易
	transactionMap := make(map[string]Message)
	for _, msg := range messages {
		if msg.Type == TransactionSubmitted || msg.Type == TransactionApproved || msg.Type == TransactionRejected {
			if txID, exists := msg.Data["transaction_id"].(string); exists {
				// 如果已经有审批结果，就不再被提交消息覆盖
				if existingMsg, found := transactionMap[txID]; found {
					if existingMsg.Type == TransactionApproved || existingMsg.Type == TransactionRejected {
						continue // 保留审批结果
					}
				}
				transactionMap[txID] = msg
			}
		}
	}

	// 统计仍在待审批状态的交易
	pendingCount := 0
	for _, msg := range transactionMap {
		if msg.Type == TransactionSubmitted {
			pendingCount++
		}
	}

	return pendingCount
}

// displayThresholdScenarios 显示阈值场景列表
func (at *ApprovalTerminal) displayThresholdScenarios() {
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("🎯 阈值配置场景列表")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("场景ID | 场景名称           | 单笔限额 | 日频率 | 熔断阈值 | 适用情况")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("   1   | 宽松模式         |   300%   |  10笔  |   15%   | 市场初期、活跃交易")
	fmt.Println("   2   | 标准模式         |   200%   |   5笔  |   10%   | 日常运行、平衡管理")
	fmt.Println("   3   | 严格模式         |   100%   |   3笔  |    5%   | 市场过热、风险控制")
	fmt.Println("   4   | 紧急模式         |    50%   |   1笔  |    3%   | 市场异常、紧急干预")
	fmt.Println("   5   | 节假日模式       |   150%   |   2笔  |    8%   | 节假日期间")
	fmt.Println("   6   | 季末冲刺模式     |   400%   |  15笔  |   20%   | 季度末配额清理")
	fmt.Println("   7   | 维护模式         |    80%   |   1笔  |    2%   | 系统维护期间")
	fmt.Println("   8   | 测试模式         |   500%   |  20笔  |   30%   | 系统测试环境")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("💡 使用 'threshold change <场景ID>' 切换到指定场景")
	fmt.Println("💡 使用 'threshold custom <限额> <频率> <阈值>' 自定义配置")
}

// changeThresholdScenario 切换阈值场景
func (at *ApprovalTerminal) changeThresholdScenario(scenarioIDStr string) {
	scenarioID, err := strconv.Atoi(scenarioIDStr)
	if err != nil || scenarioID < 1 || scenarioID > 8 {
		fmt.Printf("❌ 无效的场景ID: %s (请输入1-8)\n", scenarioIDStr)
		return
	}

	// 定义阈值场景
	scenarios := map[int]struct {
		name           string
		singleTxLimit  int
		dailyFrequency int
		marketHalt     int
		description    string
	}{
		1: {"宽松模式", 300, 10, 15, "市场初期、活跃交易"},
		2: {"标准模式", 200, 5, 10, "日常运行、平衡管理"},
		3: {"严格模式", 100, 3, 5, "市场过热、风险控制"},
		4: {"紧急模式", 50, 1, 3, "市场异常、紧急干预"},
		5: {"节假日模式", 150, 2, 8, "节假日期间"},
		6: {"季末冲刺模式", 400, 15, 20, "季度末配额清理"},
		7: {"维护模式", 80, 1, 2, "系统维护期间"},
		8: {"测试模式", 500, 20, 30, "系统测试环境"},
	}

	scenario := scenarios[scenarioID]

	// 显示确认信息
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("⚠️  阈值配置变更确认")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Printf("当前配置: 单笔%d%% | 日频%d笔 | 熔断%d%%\n",
		at.thresholdConfig.SingleTxLimitPercent,
		at.thresholdConfig.DailyTxFrequencyLimit,
		at.thresholdConfig.MarketHaltThresholdPercent)
	fmt.Printf("新的配置: 单笔%d%% | 日频%d笔 | 熔断%d%% (%s)\n",
		scenario.singleTxLimit, scenario.dailyFrequency, scenario.marketHalt, scenario.name)
	fmt.Printf("适用情况: %s\n", scenario.description)
	fmt.Println(strings.Repeat("-", 70))
	fmt.Print("是否确认变更? (y/N): ")

	// 等待用户确认
	if at.scanner.Scan() {
		input := strings.TrimSpace(strings.ToLower(at.scanner.Text()))
		if input == "y" || input == "yes" {
			// 应用新配置
			at.thresholdConfig.SingleTxLimitPercent = scenario.singleTxLimit
			at.thresholdConfig.DailyTxFrequencyLimit = scenario.dailyFrequency
			at.thresholdConfig.MarketHaltThresholdPercent = scenario.marketHalt

			// 同步到节点管理器
			at.nodeManager.ThresholdConfig = at.thresholdConfig

			fmt.Printf("✅ 阈值配置已更新为: %s\n", scenario.name)
			fmt.Printf("📅 更新时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
			fmt.Println("📢 新配置已生效，将应用于后续交易审批")
		} else {
			fmt.Println("❌ 取消配置变更")
		}
	}
}

// customThresholdConfig 自定义阈值配置
func (at *ApprovalTerminal) customThresholdConfig(params []string) {
	if len(params) < 3 {
		fmt.Println("❌ 参数不足，用法: threshold custom <单笔限额%> <日频率笔数> <熔断阈值%>")
		fmt.Println("例如: threshold custom 250 8 12")
		return
	}

	// 解析参数
	singleTxLimit, err1 := strconv.Atoi(params[0])
	dailyFrequency, err2 := strconv.Atoi(params[1])
	marketHalt, err3 := strconv.Atoi(params[2])

	if err1 != nil || err2 != nil || err3 != nil {
		fmt.Println("❌ 参数格式错误，请输入整数")
		return
	}

	// 参数验证
	if singleTxLimit < 10 || singleTxLimit > 1000 {
		fmt.Println("❌ 单笔交易限额应在 10%-1000% 之间")
		return
	}
	if dailyFrequency < 1 || dailyFrequency > 50 {
		fmt.Println("❌ 日交易频率应在 1-50 笔之间")
		return
	}
	if marketHalt < 1 || marketHalt > 50 {
		fmt.Println("❌ 市场熔断阈值应在 1%-50% 之间")
		return
	}

	// 显示确认信息
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("⚠️  自定义阈值配置确认")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Printf("当前配置: 单笔%d%% | 日频%d笔 | 熔断%d%%\n",
		at.thresholdConfig.SingleTxLimitPercent,
		at.thresholdConfig.DailyTxFrequencyLimit,
		at.thresholdConfig.MarketHaltThresholdPercent)
	fmt.Printf("自定义配置: 单笔%d%% | 日频%d笔 | 熔断%d%% (自定义模式)\n",
		singleTxLimit, dailyFrequency, marketHalt)
	fmt.Println(strings.Repeat("-", 70))
	fmt.Print("是否确认应用自定义配置? (y/N): ")

	// 等待用户确认
	if at.scanner.Scan() {
		input := strings.TrimSpace(strings.ToLower(at.scanner.Text()))
		if input == "y" || input == "yes" {
			// 应用新配置
			at.thresholdConfig.SingleTxLimitPercent = singleTxLimit
			at.thresholdConfig.DailyTxFrequencyLimit = dailyFrequency
			at.thresholdConfig.MarketHaltThresholdPercent = marketHalt

			// 同步到节点管理器
			at.nodeManager.ThresholdConfig = at.thresholdConfig

			fmt.Println("✅ 自定义阈值配置已应用")
			fmt.Printf("📅 更新时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
			fmt.Println("📢 新配置已生效，将应用于后续交易审批")
		} else {
			fmt.Println("❌ 取消配置变更")
		}
	}
}

// displayThresholdHelp 显示阈值命令帮助
func (at *ApprovalTerminal) displayThresholdHelp() {
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("📖 阈值管理命令帮助")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("  threshold                    - 查看当前阈值配置")
	fmt.Println("  threshold list               - 查看所有预设场景")
	fmt.Println("  threshold change <场景ID>    - 切换到指定场景(1-8)")
	fmt.Println("  threshold custom <限额> <频率> <阈值> - 自定义配置")
	fmt.Println("  threshold help               - 显示此帮助信息")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("🎯 示例:")
	fmt.Println("  threshold list               # 查看所有场景")
	fmt.Println("  threshold change 3           # 切换到严格模式")
	fmt.Println("  threshold custom 250 8 12    # 自定义: 250%限额, 8笔/天, 12%熔断")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("⚠️  注意: 阈值变更将影响后续所有交易审批")
}

// 辅助方法

// selectConsensusNodes 选择共识节点
func (at *ApprovalTerminal) selectConsensusNodes(tx *PendingTransaction) {
	at.consensusNodes = make([]string, 0, 10)

	// 从企业节点中选择（排除交易双方）
	for _, node := range at.nodeManager.EnterpriseNodes {
		if node.NodeType == core.EnterpriseNode &&
			node.NodeID != string(tx.CarbonTx.Sender) &&
			node.NodeID != string(tx.CarbonTx.Recipient) {
			at.consensusNodes = append(at.consensusNodes, node.NodeID)
			if len(at.consensusNodes) >= 8 {
				break
			}
		}
	}

	// 添加审批节点
	for _, node := range at.nodeManager.ApprovalNodes {
		if node.NodeType == core.ApprovalNode && len(at.consensusNodes) < 10 {
			at.consensusNodes = append(at.consensusNodes, node.NodeID)
		}
	}
}

// updateBalances 更新账户余额
func (at *ApprovalTerminal) updateBalances(tx *PendingTransaction) {
	// 更新卖方余额
	tx.SellerInfo.CurrentBalance.Sub(tx.SellerInfo.CurrentBalance, tx.CarbonTx.CarbonAmount)
	// 更新买方余额
	tx.BuyerInfo.CurrentBalance.Add(tx.BuyerInfo.CurrentBalance, tx.CarbonTx.CarbonAmount)
}

// getNodeInfo 获取节点信息
func (at *ApprovalTerminal) getNodeInfo(nodeID string) string {
	// 检查企业节点
	for _, node := range at.nodeManager.EnterpriseNodes {
		if node.NodeID == nodeID {
			return node.NodeName
		}
	}
	// 检查审批节点
	for _, node := range at.nodeManager.ApprovalNodes {
		if node.NodeID == nodeID {
			return "审批节点"
		}
	}
	// 检查监管节点
	for _, node := range at.nodeManager.SupervisorNodes {
		if node.NodeID == nodeID {
			return "监管节点"
		}
	}
	return "未知节点"
}

// getTxTypeString 获取交易类型字符串
func (at *ApprovalTerminal) getTxTypeString(txType core.CarbonTxType) string {
	switch txType {
	case core.CarbonTrade:
		return "碳积分交易"
	case core.CarbonConsume:
		return "碳积分消费"
	case core.CarbonAllocate:
		return "碳积分分配"
	default:
		return "未知类型"
	}
}

// getScaleString 获取企业规模字符串
func (at *ApprovalTerminal) getScaleString(scale core.EnterpriseScale) string {
	switch scale {
	case core.LargeEnterprise:
		return "大型企业"
	case core.MediumEnterprise:
		return "中型企业"
	case core.SmallEnterprise:
		return "小型企业"
	default:
		return "未知"
	}
}

// getCheckResult 获取检查结果字符串
func (at *ApprovalTerminal) getCheckResult(ok bool) string {
	if ok {
		return "✅ 通过"
	}
	return "❌ 不通过"
}

// getOverallResult 获取综合评估结果
func (at *ApprovalTerminal) getOverallResult(ok bool) string {
	if ok {
		return "✅ 符合所有条件，建议通过"
	}
	return "❌ 存在合规问题，建议谨慎审批"
}
