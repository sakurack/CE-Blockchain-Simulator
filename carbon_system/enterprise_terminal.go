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

// EnterpriseTerminal 企业节点终端界面
type EnterpriseTerminal struct {
	nodeManager    *AutoNodeManager
	currentNodeID  string
	currentNode    *CarbonNodeInfo
	scanner        *bufio.Scanner
	messageBroker  *MessageBroker
	terminalHelper *TerminalHelper
}

// NewEnterpriseTerminal 创建企业节点终端
func NewEnterpriseTerminal() *EnterpriseTerminal {
	return &EnterpriseTerminal{
		scanner:        bufio.NewScanner(os.Stdin),
		messageBroker:  NewMessageBroker(),
		terminalHelper: NewTerminalHelper(),
	}
}

// Start 启动企业节点终端
func (et *EnterpriseTerminal) Start() {
	// 清屏并设置终端
	fmt.Print("\033[2J\033[H") // 清屏
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("🏢 企业节点终端 - CE区块链碳积分交易系统")
	fmt.Println(strings.Repeat("=", 80))

	// 初始化节点管理器
	et.nodeManager = NewAutoNodeManager()
	if err := et.nodeManager.InitializeNodes(); err != nil {
		fmt.Printf("❌ 节点初始化失败: %v\n", err)
		return
	}

	// 选择企业节点
	if !et.selectEnterpriseNode() {
		return
	}

	fmt.Printf("\n✅ 已登录企业节点: %s (%s)\n", et.currentNodeID, et.currentNode.NodeName)
	fmt.Printf("📊 当前碳积分余额: %s 吨CO2\n", et.currentNode.CurrentBalance.String())

	et.displayHelp()
	et.runCommandLoop()
}

// selectEnterpriseNode 选择企业节点
func (et *EnterpriseTerminal) selectEnterpriseNode() bool {
	fmt.Println("\n📋 可用企业节点列表:")
	fmt.Println(strings.Repeat("-", 80))

	enterpriseNodes := make([]*CarbonNodeInfo, 0)
	for _, node := range et.nodeManager.EnterpriseNodes {
		if node.NodeType == core.EnterpriseNode {
			enterpriseNodes = append(enterpriseNodes, node)
		}
	}

	// 显示前20个企业节点供选择
	displayCount := 20
	if len(enterpriseNodes) < displayCount {
		displayCount = len(enterpriseNodes)
	}

	for i := 0; i < displayCount; i++ {
		node := enterpriseNodes[i]
		fmt.Printf("%2d. %s - %s (%s) - 余额: %s 吨CO2\n",
			i+1, node.NodeID, node.NodeName,
			et.getScaleString(node.EnterpriseScale),
			node.CurrentBalance.String())
	}

	fmt.Printf("\n请选择企业节点 (1-%d): ", displayCount)

	if !et.scanner.Scan() {
		return false
	}

	choice, err := strconv.Atoi(strings.TrimSpace(et.scanner.Text()))
	if err != nil || choice < 1 || choice > displayCount {
		fmt.Println("❌ 无效选择")
		return false
	}

	et.currentNode = enterpriseNodes[choice-1]
	et.currentNodeID = et.currentNode.NodeID
	return true
}

// displayHelp 显示帮助信息
func (et *EnterpriseTerminal) displayHelp() {
	fmt.Println("\n📖 企业节点可用命令:")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("  trade <买方ID> <数量> <原因>  - 发起碳积分交易")
	fmt.Println("  balance                      - 查看当前余额")
	fmt.Println("  transactions [my|all]        - 查看交易记录(自己/全部)")
	fmt.Println("  blocks [my|all]              - 查看区块信息(相关/全部)")
	fmt.Println("  enterprises                  - 查看所有企业节点信息")
	fmt.Println("  market                       - 查看市场概况")
	fmt.Println("  status                       - 查看节点状态")
	fmt.Println("  help                         - 显示帮助信息")
	fmt.Println("  exit                         - 退出终端")
	fmt.Println(strings.Repeat("-", 70))
}

// runCommandLoop 运行命令循环
func (et *EnterpriseTerminal) runCommandLoop() {
	for {
		// 刷新输出缓冲区
		os.Stdout.Sync()
		fmt.Printf("\n[%s]>>> ", et.currentNodeID)

		if !et.scanner.Scan() {
			break
		}

		input := strings.TrimSpace(et.scanner.Text())
		if input == "" {
			continue
		}

		parts := strings.Fields(input)
		command := strings.ToLower(parts[0])

		switch command {
		case "trade", "t":
			et.handleTradeCommand(parts)
		case "balance", "b":
			et.handleBalanceCommand()
		case "transactions", "tx":
			et.handleTransactionsCommand(parts)
		case "blocks":
			et.handleBlocksCommand(parts)
		case "enterprises", "e":
			et.handleEnterprisesCommand()
		case "market", "m":
			et.handleMarketCommand()
		case "status", "s":
			et.handleStatusCommand()
		case "help", "h":
			et.displayHelp()
		case "exit", "quit", "q":
			fmt.Println("👋 退出企业节点终端")
			return
		default:
			fmt.Printf("❌ 未知命令: %s (输入 'help' 查看帮助)\n", command)
		}
	}
}

// handleTradeCommand 处理交易命令
func (et *EnterpriseTerminal) handleTradeCommand(parts []string) {
	if len(parts) < 4 {
		fmt.Println("❌ 用法: trade <买方ID> <数量> <原因>")
		return
	}

	buyerID := parts[1]
	amountStr := parts[2]
	reason := strings.Join(parts[3:], " ")

	// 验证买方节点
	buyerNode, err := et.nodeManager.GetEnterpriseNode(buyerID)
	if err != nil {
		fmt.Printf("❌ 买方节点 %s 不存在\n", buyerID)
		return
	}

	// 解析交易数量
	amount, ok := new(big.Int).SetString(amountStr, 10)
	if !ok || amount.Cmp(big.NewInt(0)) <= 0 {
		fmt.Println("❌ 无效的交易数量")
		return
	}

	// 检查余额
	if et.currentNode.CurrentBalance.Cmp(amount) < 0 {
		fmt.Printf("❌ 余额不足! 当前余额: %s, 交易数量: %s\n",
			et.currentNode.CurrentBalance.String(), amount.String())
		return
	}

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("🔄 发起碳积分交易")
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("卖方: %s (%s)\n", et.currentNodeID, et.currentNode.NodeName)
	fmt.Printf("买方: %s (%s)\n", buyerID, buyerNode.NodeName)
	fmt.Printf("数量: %s 吨CO2\n", amount.String())
	fmt.Printf("原因: %s\n", reason)
	fmt.Printf("时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println(strings.Repeat("-", 60))

	// 创建碳积分交易
	carbonTx := core.NewCarbonTransaction(
		et.currentNodeID,
		buyerID,
		amount,
		core.CarbonTrade,
		reason,
	)

	fmt.Println("📤 交易已提交，等待审批节点处理...")
	txID := fmt.Sprintf("%x", carbonTx.TxHash)
	fmt.Printf("交易ID: %s\n", txID)

	// 发布交易消息到消息代理器
	if err := et.messageBroker.PublishTransaction(carbonTx, et.currentNodeID); err != nil {
		fmt.Printf("⚠️ 消息发布失败: %v\n", err)
	} else {
		fmt.Println("✅ 交易消息已发布到系统")
	}

	fmt.Println("💡 请在审批节点终端查看和处理此交易")
}

// handleBalanceCommand 处理余额查询命令
func (et *EnterpriseTerminal) handleBalanceCommand() {
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("💰 碳积分余额信息")
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("节点ID: %s\n", et.currentNodeID)
	fmt.Printf("企业名称: %s\n", et.currentNode.NodeName)
	fmt.Printf("企业规模: %s\n", et.getScaleString(et.currentNode.EnterpriseScale))
	fmt.Printf("年度配额: %s 吨CO2\n", et.currentNode.AnnualQuota.String())
	fmt.Printf("当前余额: %s 吨CO2\n", et.currentNode.CurrentBalance.String())
	fmt.Printf("配额分配日期: %s\n", time.Now().Format("2006-01-02"))

	// 计算使用率
	used := new(big.Int).Sub(et.currentNode.AnnualQuota, et.currentNode.CurrentBalance)
	usageRate := float64(used.Int64()) / float64(et.currentNode.AnnualQuota.Int64()) * 100
	fmt.Printf("配额使用率: %.2f%%\n", usageRate)
	fmt.Println(strings.Repeat("-", 50))
}

// handleTransactionsCommand 处理交易记录查询命令
func (et *EnterpriseTerminal) handleTransactionsCommand(parts []string) {
	// 判断查询类型
	viewType := "my" // 默认查看自己的
	if len(parts) > 1 {
		switch strings.ToLower(parts[1]) {
		case "all", "a":
			viewType = "all"
		case "my", "m":
			viewType = "my"
		default:
			fmt.Printf("❌ 无效参数: %s (使用 my/all)\n", parts[1])
			return
		}
	}

	if viewType == "all" {
		et.handleAllTransactionsCommand()
	} else {
		et.handleMyTransactionsCommand()
	}
}

// handleMyTransactionsCommand 处理查看自己交易记录
func (et *EnterpriseTerminal) handleMyTransactionsCommand() {
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("📋 上链交易记录 (企业节点视图)")
	fmt.Println(strings.Repeat("-", 80))

	// 模拟显示交易记录（实际应该从区块链查询）
	fmt.Printf("节点: %s (%s)\n", et.currentNodeID, et.currentNode.NodeName)
	fmt.Println()

	// 这里应该查询实际的区块链数据
	fmt.Println("📝 最近交易记录:")
	fmt.Println("时间                 | 类型 | 对方节点 | 数量(吨CO2) | 交易状态")
	fmt.Println(strings.Repeat("-", 80))

	// 示例数据
	transactions := []struct {
		time   string
		txType string
		peer   string
		amount string
		status string
	}{
		{"2024-01-15 14:30:25", "出售", "E023", "150", "已确认"},
		{"2024-01-14 09:15:42", "购买", "E067", "200", "已确认"},
		{"2024-01-13 16:22:18", "出售", "E089", "100", "已确认"},
	}

	for _, tx := range transactions {
		fmt.Printf("%-19s | %-4s | %-8s | %10s | %s\n",
			tx.time, tx.txType, tx.peer, tx.amount, tx.status)
	}

	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("💡 企业节点视图: 只显示本节点相关交易的基本信息")
}

// handleAllTransactionsCommand 处理查看所有交易记录
func (et *EnterpriseTerminal) handleAllTransactionsCommand() {
	// 清理输出缓冲区
	os.Stdout.Sync()
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("🌍 全网交易记录 (企业节点视图)")
	fmt.Println(strings.Repeat("-", 80))

	// 从消息代理获取所有交易
	messages, err := et.messageBroker.GetNewMessages(time.Time{})
	if err != nil {
		fmt.Printf("❌ 获取交易数据失败: %v\n", err)
		return
	}

	if len(messages) == 0 {
		fmt.Println("💡 暂无交易记录")
		return
	}

	// 统计交易状态
	transactionMap := make(map[string]Message)
	for _, msg := range messages {
		if msg.Type == TransactionSubmitted || msg.Type == TransactionApproved || msg.Type == TransactionRejected {
			if txID, exists := msg.Data["transaction_id"].(string); exists {
				// 保留最新状态
				if existingMsg, found := transactionMap[txID]; found {
					if existingMsg.Type == TransactionApproved || existingMsg.Type == TransactionRejected {
						continue // 保留审批结果
					}
				}
				transactionMap[txID] = msg
			}
		}
	}

	fmt.Println("📋 所有交易记录:")
	fmt.Println("交易ID           | 卖方     | 买方     | 数量(吨CO2) | 状态   | 时间")
	fmt.Println(strings.Repeat("-", 75))

	count := 0
	for _, msg := range transactionMap {
		if count >= 10 { // 限制显示数量
			break
		}

		txID := ""
		sender := ""
		recipient := ""
		amount := ""
		status := ""

		if id, ok := msg.Data["transaction_id"].(string); ok && len(id) > 8 {
			txID = id[:8] + "..."
		}
		if s, ok := msg.Data["sender"].(string); ok {
			sender = s
		}
		if r, ok := msg.Data["recipient"].(string); ok {
			recipient = r
		}
		if a, ok := msg.Data["amount"].(string); ok {
			amount = a
		}

		switch msg.Type {
		case TransactionSubmitted:
			status = "待审批"
		case TransactionApproved:
			status = "已通过"
		case TransactionRejected:
			status = "已拒绝"
		}

		fmt.Printf("%-16s | %-8s | %-8s | %10s | %-6s | %s\n",
			txID, sender, recipient, amount, status, msg.Timestamp.Format("01-02 15:04"))
		count++
	}

	fmt.Println(strings.Repeat("-", 75))
	fmt.Printf("📊 显示了 %d 条交易记录 (全网共 %d 条)\n", count, len(transactionMap))
	fmt.Println("💡 企业节点可以查看所有公开交易信息，但无法查看审批详情")
}

// handleBlocksCommand 处理区块信息查询命令
func (et *EnterpriseTerminal) handleBlocksCommand(parts []string) {
	// 判断查询类型
	viewType := "my" // 默认查看相关的
	if len(parts) > 1 {
		switch strings.ToLower(parts[1]) {
		case "all", "a":
			viewType = "all"
		case "my", "m":
			viewType = "my"
		default:
			fmt.Printf("❌ 无效参数: %s (使用 my/all)\n", parts[1])
			return
		}
	}

	if viewType == "all" {
		et.handleAllBlocksCommand()
	} else {
		et.handleMyBlocksCommand()
	}
}

// handleMyBlocksCommand 处理查看相关区块
func (et *EnterpriseTerminal) handleMyBlocksCommand() {
	// 使用终端助手清理显示
	et.terminalHelper.PrintHeader("🔗 相关区块信息 (企业节点视图)", 80)

	fmt.Printf("节点: %s (%s)\n", et.currentNodeID, et.currentNode.NodeName)
	fmt.Println()

	// 模拟显示区块信息
	fmt.Println("📦 包含本节点交易的区块:")
	fmt.Println("区块高度 | 区块哈希                     | 交易数 | 时间戳")
	fmt.Println(strings.Repeat("-", 80))

	// 从消息系统获取真实区块数据
	messages, err := et.messageBroker.GetNewMessages(time.Time{})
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
		fmt.Println(strings.Repeat("-", 80))
		return
	}

	// 显示最新的5个区块
	count := 0
	maxDisplay := 5
	for i := len(blockMessages) - 1; i >= 0 && count < maxDisplay; i-- {
		msg := blockMessages[i]
		height := ""
		hash := ""
		txCount := ""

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

		fmt.Printf("%-8s | %-29s | %-6s | %s\n",
			height, hash, txCount, msg.Timestamp.Format("2006-01-02 15:04:05"))
		count++
	}

	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("⚠️  企业节点权限限制:")
	fmt.Println("   - 只能查看交易基本信息")
	fmt.Println("   - 无法查看审批节点信息")
	fmt.Println("   - 无法查看共识组成员")
	fmt.Println("   - 无法查看监管审计信息")
}

// handleAllBlocksCommand 处理查看所有区块
func (et *EnterpriseTerminal) handleAllBlocksCommand() {
	// 清理输出缓冲区
	os.Stdout.Sync()
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("🌍 全网区块信息 (企业节点视图)")
	fmt.Println(strings.Repeat("-", 80))

	// 从消息代理获取区块信息
	messages, err := et.messageBroker.GetNewMessages(time.Time{})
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
		return
	}

	fmt.Println("📦 最新区块列表:")
	fmt.Println("区块高度 | 区块哈希                     | 交易数 | 生成时间")
	fmt.Println(strings.Repeat("-", 80))

	// 显示最新的10个区块
	count := 0
	for i := len(blockMessages) - 1; i >= 0 && count < 10; i-- {
		msg := blockMessages[i]
		height := ""
		hash := ""
		txCount := ""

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
			txCount = "1" // 默认值
		}

		fmt.Printf("%-8s | %-29s | %-6s | %s\n",
			height, hash, txCount, msg.Timestamp.Format("2006-01-02 15:04:05"))
		count++
	}

	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("📊 显示了 %d 个区块 (全网共 %d 个)\n", count, len(blockMessages))
	fmt.Println("💡 企业节点可以查看所有公开区块信息，但无法查看内部细节")
}

// handleStatusCommand 处理状态查询命令
func (et *EnterpriseTerminal) handleStatusCommand() {
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("📊 企业节点状态")
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("节点ID: %s\n", et.currentNodeID)
	fmt.Printf("节点名称: %s\n", et.currentNode.NodeName)
	fmt.Printf("节点类型: 企业节点\n")
	fmt.Printf("企业规模: %s\n", et.getScaleString(et.currentNode.EnterpriseScale))
	fmt.Printf("节点状态: 在线\n")
	fmt.Printf("连接状态: 已连接到区块链网络\n")
	fmt.Printf("最后活动: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println(strings.Repeat("-", 60))
}

// handleEnterprisesCommand 处理企业节点列表查询
func (et *EnterpriseTerminal) handleEnterprisesCommand() {
	// 清理输出缓冲区
	os.Stdout.Sync()
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("🏢 企业节点列表")
	fmt.Println(strings.Repeat("-", 80))

	// 获取所有企业节点
	enterpriseNodes := et.nodeManager.GetEnterpriseNodesList()
	if len(enterpriseNodes) == 0 {
		fmt.Println("💡 暂无企业节点数据")
		return
	}

	fmt.Println("节点ID | 企业名称                 | 规模 | 年度配额(吨) | 当前余额(吨) | 使用率")
	fmt.Println(strings.Repeat("-", 80))

	for _, node := range enterpriseNodes {
		// 计算使用率
		used := new(big.Int).Sub(node.AnnualQuota, node.CurrentBalance)
		usageRate := float64(used.Int64()) / float64(node.AnnualQuota.Int64()) * 100

		scaleStr := et.getScaleString(node.EnterpriseScale)
		fmt.Printf("%-6s | %-20s | %-4s | %12s | %12s | %6.1f%%\n",
			node.NodeID,
			node.NodeName,
			scaleStr,
			node.AnnualQuota.String(),
			node.CurrentBalance.String(),
			usageRate)
	}

	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("📊 共 %d 家企业节点\n", len(enterpriseNodes))
	fmt.Println("💡 企业节点可以查看所有公开的企业信息")
}

// handleMarketCommand 处理市场概况查询
func (et *EnterpriseTerminal) handleMarketCommand() {
	// 清理输出缓冲区
	os.Stdout.Sync()
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("📊 碳积分交易市场概况")
	fmt.Println(strings.Repeat("-", 80))

	// 从消息代理获取交易数据
	messages, err := et.messageBroker.GetNewMessages(time.Time{})
	if err != nil {
		fmt.Printf("❌ 获取市场数据失败: %v\n", err)
		return
	}

	// 统计交易数据
	totalTx := 0
	approvedTx := 0
	rejectedTx := 0
	pendingTx := 0
	totalVolume := big.NewInt(0)

	transactionMap := make(map[string]Message)
	for _, msg := range messages {
		if msg.Type == TransactionSubmitted || msg.Type == TransactionApproved || msg.Type == TransactionRejected {
			if txID, exists := msg.Data["transaction_id"].(string); exists {
				if existingMsg, found := transactionMap[txID]; found {
					if existingMsg.Type == TransactionApproved || existingMsg.Type == TransactionRejected {
						continue
					}
				}
				transactionMap[txID] = msg
			}
		}
	}

	for _, msg := range transactionMap {
		totalTx++
		switch msg.Type {
		case TransactionApproved:
			approvedTx++
			if amountStr, ok := msg.Data["amount"].(string); ok {
				if amount, err := strconv.ParseInt(amountStr, 10, 64); err == nil {
					totalVolume.Add(totalVolume, big.NewInt(amount))
				}
			}
		case TransactionRejected:
			rejectedTx++
		case TransactionSubmitted:
			pendingTx++
		}
	}

	// 显示市场数据
	fmt.Println("📊 交易统计:")
	fmt.Printf("  总交易数:     %d 笔\n", totalTx)
	fmt.Printf("  已成交:       %d 笔 (%.1f%%)\n", approvedTx, float64(approvedTx)/float64(totalTx)*100)
	fmt.Printf("  已拒绝:       %d 笔 (%.1f%%)\n", rejectedTx, float64(rejectedTx)/float64(totalTx)*100)
	fmt.Printf("  待审批:       %d 笔 (%.1f%%)\n", pendingTx, float64(pendingTx)/float64(totalTx)*100)
	fmt.Printf("  成交量:       %s 吨CO2\n", totalVolume.String())
	fmt.Println()

	// 获取企业节点数据
	enterpriseNodes := et.nodeManager.GetEnterpriseNodesList()
	totalQuota := big.NewInt(0)
	totalBalance := big.NewInt(0)

	for _, node := range enterpriseNodes {
		totalQuota.Add(totalQuota, node.AnnualQuota)
		totalBalance.Add(totalBalance, node.CurrentBalance)
	}

	fmt.Println("🏢 市场概况:")
	fmt.Printf("  参与企业:     %d 家\n", len(enterpriseNodes))
	fmt.Printf("  总配额:       %s 吨CO2\n", totalQuota.String())
	fmt.Printf("  剩余配额:     %s 吨CO2\n", totalBalance.String())
	used := new(big.Int).Sub(totalQuota, totalBalance)
	fmt.Printf("  已使用配额:   %s 吨CO2\n", used.String())
	usageRate := float64(used.Int64()) / float64(totalQuota.Int64()) * 100
	fmt.Printf("  市场活跃度:   %.2f%%\n", usageRate)

	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("💡 企业节点可以查看公开的市场数据和统计信息")
}

// getScaleString 获取企业规模字符串
func (et *EnterpriseTerminal) getScaleString(scale core.EnterpriseScale) string {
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
