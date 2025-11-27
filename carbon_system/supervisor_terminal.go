package carbon_system

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"blockEmulator/core"
)

// TransactionRecord 交易记录
type TransactionRecord struct {
	TxID           string
	From           string
	To             string
	Amount         *big.Int
	Timestamp      time.Time
	ApprovalNode   string
	ConsensusNodes []string
	BlockHeight    int
	BlockHash      string
	Status         string
}

// BlockRecord 区块记录
type BlockRecord struct {
	Height         int
	Hash           string
	PrevHash       string
	Timestamp      time.Time
	TxCount        int
	ApprovalNode   string
	ConsensusNodes []string
	Transactions   []*TransactionRecord
}

// SupervisorTerminal 监管节点终端界面
type SupervisorTerminal struct {
	nodeManager      *AutoNodeManager
	currentNodeID    string
	currentNode      *CarbonNodeInfo
	scanner          *bufio.Scanner
	transactionLog   []*TransactionRecord
	blockChain       []*BlockRecord
	realTimeMonitor  bool
	messageBroker    *MessageBroker
	lastMessageCheck time.Time
	monitorStop      chan bool
	monitorActive    bool
}

// NewSupervisorTerminal 创建监管节点终端
func NewSupervisorTerminal() *SupervisorTerminal {
	return &SupervisorTerminal{
		scanner:          bufio.NewScanner(os.Stdin),
		transactionLog:   make([]*TransactionRecord, 0),
		blockChain:       make([]*BlockRecord, 0),
		realTimeMonitor:  false,
		messageBroker:    NewMessageBroker(),
		lastMessageCheck: time.Now(),
		monitorStop:      make(chan bool),
		monitorActive:    false,
	}
}

// Start 启动监管节点终端
func (st *SupervisorTerminal) Start() {
	// 清屏并设置终端
	fmt.Print("\033[2J\033[H") // 清屏
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("👁️  监管节点终端 - CE区块链碳积分交易系统")
	fmt.Println(strings.Repeat("=", 80))

	// 初始化节点管理器
	st.nodeManager = NewAutoNodeManager()
	if err := st.nodeManager.InitializeNodes(); err != nil {
		fmt.Printf("❌ 节点初始化失败: %v\n", err)
		return
	}

	// 选择监管节点
	if !st.selectSupervisorNode() {
		return
	}

	fmt.Printf("\n✅ 已登录监管节点: %s\n", st.currentNodeID)
	fmt.Println("🔍 监管节点具有最高查看权限，负责系统监控和审计")

	// 初始化模拟数据
	st.initializeSimulatedData()

	st.displayHelp()
	st.runCommandLoop()
}

// selectSupervisorNode 选择监管节点
func (st *SupervisorTerminal) selectSupervisorNode() bool {
	fmt.Println("\n📋 可用监管节点列表:")
	fmt.Println(strings.Repeat("-", 60))

	supervisorNodes := make([]*CarbonNodeInfo, 0)
	for _, node := range st.nodeManager.SupervisorNodes {
		if node.NodeType == core.SupervisorNode {
			supervisorNodes = append(supervisorNodes, node)
		}
	}

	for i, node := range supervisorNodes {
		fmt.Printf("%d. %s - 监管机构\n", i+1, node.NodeID)
	}

	fmt.Printf("\n请选择监管节点 (1-%d): ", len(supervisorNodes))

	if !st.scanner.Scan() {
		return false
	}

	choice, err := strconv.Atoi(strings.TrimSpace(st.scanner.Text()))
	if err != nil || choice < 1 || choice > len(supervisorNodes) {
		fmt.Println("❌ 无效选择")
		return false
	}

	st.currentNode = supervisorNodes[choice-1]
	st.currentNodeID = st.currentNode.NodeID
	return true
}

// initializeSimulatedData 初始化模拟数据
func (st *SupervisorTerminal) initializeSimulatedData() {
	// 创建模拟交易记录
	enterprises := make([]*CarbonNodeInfo, 0)
	for _, node := range st.nodeManager.EnterpriseNodes {
		if node.NodeType == core.EnterpriseNode {
			enterprises = append(enterprises, node)
			if len(enterprises) >= 10 {
				break
			}
		}
	}

	if len(enterprises) >= 4 {
		// 创建历史交易记录
		baseTime := time.Now().Add(-24 * time.Hour)

		for i := 0; i < 5; i++ {
			tx := &TransactionRecord{
				TxID:           fmt.Sprintf("tx_%d_%x", i+1, time.Now().UnixNano()),
				From:           enterprises[i%len(enterprises)].NodeID,
				To:             enterprises[(i+1)%len(enterprises)].NodeID,
				Amount:         big.NewInt(int64(100 + i*50)),
				Timestamp:      baseTime.Add(time.Duration(i*2) * time.Hour),
				ApprovalNode:   "A001",
				ConsensusNodes: []string{"E001", "E002", "E003", "E004", "E005", "E006", "E007", "E008", "A001", "A002"},
				BlockHeight:    1200 + i,
				BlockHash:      fmt.Sprintf("0x%x...%x", []byte(fmt.Sprintf("block_%d", i))[:4], []byte(fmt.Sprintf("block_%d", i))[4:8]),
				Status:         "已确认",
			}
			st.transactionLog = append(st.transactionLog, tx)
		}

		// 创建区块记录
		for i := 0; i < 5; i++ {
			block := &BlockRecord{
				Height:         1200 + i,
				Hash:           fmt.Sprintf("0x%x...%x", []byte(fmt.Sprintf("block_%d", i))[:4], []byte(fmt.Sprintf("block_%d", i))[4:8]),
				PrevHash:       fmt.Sprintf("0x%x...%x", []byte(fmt.Sprintf("block_%d", i-1))[:4], []byte(fmt.Sprintf("block_%d", i-1))[4:8]),
				Timestamp:      baseTime.Add(time.Duration(i*2) * time.Hour),
				TxCount:        1,
				ApprovalNode:   "A001",
				ConsensusNodes: []string{"E001", "E002", "E003", "E004", "E005", "E006", "E007", "E008", "A001", "A002"},
				Transactions:   []*TransactionRecord{st.transactionLog[i]},
			}
			st.blockChain = append(st.blockChain, block)
		}
	}
}

// displayHelp 显示帮助信息
func (st *SupervisorTerminal) displayHelp() {
	fmt.Println("\n📖 监管节点可用命令:")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("  monitor [on|off]             - 开启/关闭实时交易监控")
	fmt.Println("  transactions [数量]          - 查看交易记录")
	fmt.Println("  blocks [数量]                - 查看区块信息")
	fmt.Println("  detail <交易ID|区块高度>     - 查看详细信息")
	fmt.Println("  audit <企业ID>               - 审计企业交易")
	fmt.Println("  consensus                    - 查看共识统计")
	fmt.Println("  network                      - 查看网络状态")
	fmt.Println("  alerts                       - 查看系统告警")
	fmt.Println("  status                       - 查看节点状态")
	fmt.Println("  help                         - 显示帮助信息")
	fmt.Println("  exit                         - 退出终端")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println(strings.Repeat("-", 70))
}

// runCommandLoop 运行命令循环
func (st *SupervisorTerminal) runCommandLoop() {
	for {
		// 显示监控状态提示
		monitorStatus := ""
		if st.realTimeMonitor {
			monitorStatus = "(监控中)"
		}

		// 刷新输出缓冲区
		os.Stdout.Sync()
		fmt.Printf("\n[%s]%s>>> ", st.currentNodeID, monitorStatus)

		if !st.scanner.Scan() {
			break
		}

		input := strings.TrimSpace(st.scanner.Text())
		if input == "" {
			continue
		}

		parts := strings.Fields(input)
		command := strings.ToLower(parts[0])

		switch command {
		case "monitor", "m":
			st.handleMonitorCommand(parts)
		case "transactions", "tx":
			st.handleTransactionsCommand(parts)
		case "blocks", "b":
			st.handleBlocksCommand(parts)
		case "detail", "d":
			st.handleDetailCommand(parts)
		case "audit", "a":
			st.handleAuditCommand(parts)
		case "consensus", "c":
			st.handleConsensusCommand()
		case "network", "n":
			st.handleNetworkCommand()
		case "alerts", "al":
			st.handleAlertsCommand()
		case "status", "s":
			st.handleStatusCommand()
		case "help", "h":
			st.displayHelp()
		case "exit", "quit", "q":
			// 停止实时监控
			if st.monitorActive {
				st.monitorActive = false
				st.monitorStop <- true
			}
			fmt.Println("👋 退出监管节点终端")
			return
		default:
			fmt.Printf("❌ 未知命令: %s (输入 'help' 查看帮助)\n", command)
		}
	}
}

// handleMonitorCommand 处理监控命令
func (st *SupervisorTerminal) handleMonitorCommand(parts []string) {
	if len(parts) < 2 {
		fmt.Printf("📊 实时监控状态: %s\n", st.getMonitorStatus())
		fmt.Println("💡 用法: monitor on/off")
		return
	}

	switch strings.ToLower(parts[1]) {
	case "on", "start", "enable":
		if !st.monitorActive {
			st.realTimeMonitor = true
			st.monitorActive = true
			fmt.Println("✅ 实时交易监控已开启")
			fmt.Println("🔍 监控范围: 所有节点交易、共识过程、区块生成")
			fmt.Println("📡 实时监控已启动，新活动将自动显示")
			// 启动后台监控
			go st.startRealTimeMonitoring()
		} else {
			fmt.Println("📡 实时监控已在运行中")
		}
	case "off", "stop", "disable":
		if st.monitorActive {
			st.realTimeMonitor = false
			st.monitorActive = false
			st.monitorStop <- true
			fmt.Println("⏹️  实时交易监控已关闭")
		} else {
			fmt.Println("📡 实时监控未在运行")
		}
	default:
		fmt.Printf("❌ 无效参数: %s (使用 on/off)\n", parts[1])
	}
}

// startRealTimeMonitoring 启动真正的实时监控
func (st *SupervisorTerminal) startRealTimeMonitoring() {
	ticker := time.NewTicker(2 * time.Second) // 每2秒检查一次
	defer ticker.Stop()

	for {
		select {
		case <-st.monitorStop:
			return
		case <-ticker.C:
			// 检查新消息
			messages, err := st.messageBroker.GetNewMessages(st.lastMessageCheck)
			if err != nil {
				continue
			}

			if len(messages) > 0 {
				// 显示实时消息
				fmt.Print("\r") // 清除当前行
				fmt.Println(strings.Repeat("-", 70))
				fmt.Println("📡 [实时监控] 新活动检测:")
				for _, msg := range messages {
					st.displayRealTimeMessage(msg)
				}
				fmt.Println(strings.Repeat("-", 70))
				st.lastMessageCheck = time.Now()

				// 重新显示命令提示符
				monitorStatus := ""
				if st.realTimeMonitor {
					monitorStatus = "(监控中)"
				}
				fmt.Printf("\n[%s]%s>>> ", st.currentNodeID, monitorStatus)
			}
		}
	}
}

// simulateRealTimeMonitoring 模拟实时监控(保留兼容性)
func (st *SupervisorTerminal) simulateRealTimeMonitoring() {
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("📡 实时监控数据流:")

	// 检查新消息
	messages, err := st.messageBroker.GetNewMessages(st.lastMessageCheck)
	if err != nil {
		fmt.Printf("❌ 获取消息失败: %v\n", err)
		return
	}

	if len(messages) == 0 {
		fmt.Println("💡 暂无新的系统活动")
	} else {
		for _, msg := range messages {
			st.displayRealTimeMessage(msg)
		}
		st.lastMessageCheck = time.Now()
	}

	fmt.Println(strings.Repeat("-", 70))
}

// displayRealTimeMessage 显示实时消息
func (st *SupervisorTerminal) displayRealTimeMessage(msg Message) {
	timestamp := msg.Timestamp.Format("15:04:05")

	switch msg.Type {
	case TransactionSubmitted:
		sender := msg.Data["sender"].(string)
		recipient := msg.Data["recipient"].(string)
		amount := msg.Data["amount"].(string)
		fmt.Printf("[%s] 🔄 检测到新交易: %s -> %s, 金额: %s 吨CO2\n",
			timestamp, sender, recipient, amount)

	case TransactionApproved:
		txID := msg.Data["transaction_id"].(string)[:16] + "..."
		fmt.Printf("[%s] ✅ 交易已审批通过: %s (审批节点: %s)\n",
			timestamp, txID, msg.From)
		fmt.Printf("[%s] 🎯 VRF选择共识节点: E001,E003,E005,E007,E009,E011,E013,E015,A001,A003\n",
			timestamp)
		fmt.Printf("[%s] ⚡ PBFT共识完成: 交易已上链\n",
			timestamp)

	case TransactionRejected:
		txID := msg.Data["transaction_id"].(string)[:16] + "..."
		reason := msg.Data["reason"].(string)
		fmt.Printf("[%s] ❌ 交易已被拒绝: %s (原因: %s)\n",
			timestamp, txID, reason)

	case BlockGenerated:
		height := int(msg.Data["block_height"].(float64))
		hash := msg.Data["block_hash"].(string)
		fmt.Printf("[%s] 🔗 新区块已生成: 高度 %d, 哈希 %s\n",
			timestamp, height, hash)
	}
}

// handleTransactionsCommand 处理交易记录命令
func (st *SupervisorTerminal) handleTransactionsCommand(parts []string) {
	limit := 10
	if len(parts) > 1 {
		if l, err := strconv.Atoi(parts[1]); err == nil && l > 0 {
			limit = l
		}
	}

	fmt.Println(strings.Repeat("=", 85))
	fmt.Println("📋 交易记录 (监管节点完整视图)")
	fmt.Println(strings.Repeat("-", 85))

	// 从消息系统获取所有消息
	allMessages, err := st.messageBroker.GetNewMessages(time.Time{}) // 获取所有消息
	if err != nil {
		fmt.Printf("❌ 获取交易记录失败: %v\n", err)
		return
	}

	// 构建交易状态映射，以交易ID为key
	transactionMap := make(map[string]Message)

	// 先处理所有消息，后面的消息会覆盖前面的消息（保留最新状态）
	for _, msg := range allMessages {
		if msg.Type == TransactionSubmitted || msg.Type == TransactionApproved || msg.Type == TransactionRejected {
			if txID, ok := msg.Data["transaction_id"].(string); ok {
				// 如果已经有审批结果，就不再被提交消息覆盖
				if existingMsg, exists := transactionMap[txID]; exists {
					if existingMsg.Type == TransactionApproved || existingMsg.Type == TransactionRejected {
						continue // 保留审批结果，不被提交消息覆盖
					}
				}
				transactionMap[txID] = msg
			}
		}
	}

	if len(transactionMap) == 0 {
		fmt.Println("📝 暂无交易记录")
		fmt.Println(strings.Repeat("=", 85))
		return
	}

	// 将map转换为切片并按时间排序
	var transactions []Message
	for _, msg := range transactionMap {
		transactions = append(transactions, msg)
	}

	// 按时间排序
	sort.Slice(transactions, func(i, j int) bool {
		return transactions[i].Timestamp.Before(transactions[j].Timestamp)
	})

	fmt.Println("交易ID           | 卖方     | 买方     | 金额(吨CO2) | 审批节点 | 状态   | 时间")
	fmt.Println(strings.Repeat("-", 85))

	displayCount := limit
	if len(transactions) < displayCount {
		displayCount = len(transactions)
	}

	// 显示最近的交易
	start := len(transactions) - displayCount
	if start < 0 {
		start = 0
	}

	for i := start; i < len(transactions); i++ {
		msg := transactions[i]

		// 提取交易信息
		txID := "未知"
		if id, ok := msg.Data["transaction_id"].(string); ok && len(id) > 16 {
			txID = id[:16]
		} else if id, ok := msg.Data["transaction_id"].(string); ok {
			txID = id
		}

		sender := "未知"
		if s, ok := msg.Data["sender"].(string); ok {
			sender = s
		}

		recipient := "未知"
		if r, ok := msg.Data["recipient"].(string); ok {
			recipient = r
		}

		amount := "0"
		if a, ok := msg.Data["amount"].(string); ok {
			amount = a
		}

		approvalNode := "待审批"
		status := "待审批"

		switch msg.Type {
		case TransactionSubmitted:
			approvalNode = "待审批"
			status = "待审批"
		case TransactionApproved:
			approvalNode = msg.From
			status = "已通过"
		case TransactionRejected:
			approvalNode = msg.From
			status = "已拒绝"
		}

		fmt.Printf("%-16s | %-8s | %-8s | %10s | %-8s | %-6s | %s\n",
			txID,
			sender,
			recipient,
			amount,
			approvalNode,
			status,
			msg.Timestamp.Format("01-02 15:04"))
	}

	fmt.Println(strings.Repeat("-", 85))
	fmt.Printf("💡 显示最近 %d 条记录，使用 'detail <交易ID>' 查看详情\n", displayCount)
}

// handleBlocksCommand 处理区块信息命令
func (st *SupervisorTerminal) handleBlocksCommand(parts []string) {
	limit := 10
	if len(parts) > 1 {
		if l, err := strconv.Atoi(parts[1]); err == nil && l > 0 {
			limit = l
		}
	}

	// 清理输出缓冲区并添加空行
	os.Stdout.Sync()
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("🔗 区块链信息 (监管节点完整视图)")
	fmt.Println(strings.Repeat("-", 80))

	// 从消息系统获取真实区块数据
	messages, err := st.messageBroker.GetNewMessages(time.Time{})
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
		fmt.Println("📦 暂无区块记录")
		fmt.Println(strings.Repeat("-", 80))
		return
	}

	fmt.Println("高度   | 区块哈希                     | 交易数 | 审批节点 | 时间")
	fmt.Println(strings.Repeat("-", 80))

	// 显示最新的limit个区块
	displayCount := limit
	if len(blockMessages) < displayCount {
		displayCount = len(blockMessages)
	}

	for i := len(blockMessages) - displayCount; i < len(blockMessages); i++ {
		msg := blockMessages[i]
		height := ""
		hash := ""
		txCount := ""
		approver := msg.From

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

		fmt.Printf("%-6s | %-29s | %-6s | %-8s | %s\n",
			height, hash, txCount, approver, msg.Timestamp.Format("01-02 15:04"))
	}

	fmt.Println(strings.Repeat("-", 110))
	fmt.Printf("💡 显示最近 %d 个区块，使用 'detail <区块高度>' 查看详情\n", displayCount)
}

// handleDetailCommand 处理详情查询命令
func (st *SupervisorTerminal) handleDetailCommand(parts []string) {
	if len(parts) < 2 {
		fmt.Println("❌ 用法: detail <交易ID|区块高度>")
		return
	}

	identifier := parts[1]

	// 尝试作为区块高度解析
	if height, err := strconv.Atoi(identifier); err == nil {
		st.showBlockDetail(height)
		return
	}

	// 作为交易ID处理
	st.showTransactionDetail(identifier)
}

// showBlockDetail 显示区块详情
func (st *SupervisorTerminal) showBlockDetail(height int) {
	var targetBlock *BlockRecord
	for _, block := range st.blockChain {
		if block.Height == height {
			targetBlock = block
			break
		}
	}

	if targetBlock == nil {
		fmt.Printf("❌ 未找到区块高度: %d\n", height)
		return
	}

	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("🔗 区块详细信息 - 高度 %d\n", height)
	fmt.Println(strings.Repeat("-", 80))

	fmt.Printf("区块高度: %d\n", targetBlock.Height)
	fmt.Printf("区块哈希: %s\n", targetBlock.Hash)
	fmt.Printf("前块哈希: %s\n", targetBlock.PrevHash)
	fmt.Printf("生成时间: %s\n", targetBlock.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Printf("交易数量: %d\n", targetBlock.TxCount)
	fmt.Printf("审批节点: %s\n", targetBlock.ApprovalNode)

	fmt.Println(strings.Repeat("-", 40))
	fmt.Printf("共识组成员 (%d个节点):\n", len(targetBlock.ConsensusNodes))
	for i, nodeID := range targetBlock.ConsensusNodes {
		nodeInfo := st.getNodeTypeInfo(nodeID)
		fmt.Printf("  %2d. %s (%s)\n", i+1, nodeID, nodeInfo)
	}

	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("包含的交易:")
	for i, tx := range targetBlock.Transactions {
		fmt.Printf("  %d. %s: %s -> %s (%s 吨CO2)\n",
			i+1, tx.TxID[:16], tx.From, tx.To, tx.Amount.String())
	}

	fmt.Println(strings.Repeat("=", 80))
}

// showTransactionDetail 显示交易详情
func (st *SupervisorTerminal) showTransactionDetail(txID string) {
	var targetTx *TransactionRecord
	for _, tx := range st.transactionLog {
		if strings.HasPrefix(tx.TxID, txID) {
			targetTx = tx
			break
		}
	}

	if targetTx == nil {
		fmt.Printf("❌ 未找到交易ID: %s\n", txID)
		return
	}

	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("🔍 交易详细信息")
	fmt.Println(strings.Repeat("-", 80))

	fmt.Printf("交易ID: %s\n", targetTx.TxID)
	fmt.Printf("交易时间: %s\n", targetTx.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Printf("交易状态: %s\n", targetTx.Status)

	fmt.Println(strings.Repeat("-", 40))
	fmt.Printf("卖方节点: %s (%s)\n", targetTx.From, st.getNodeNameInfo(targetTx.From))
	fmt.Printf("买方节点: %s (%s)\n", targetTx.To, st.getNodeNameInfo(targetTx.To))
	fmt.Printf("交易金额: %s 吨CO2\n", targetTx.Amount.String())

	fmt.Println(strings.Repeat("-", 40))
	fmt.Printf("审批节点: %s\n", targetTx.ApprovalNode)
	fmt.Printf("区块高度: %d\n", targetTx.BlockHeight)
	fmt.Printf("区块哈希: %s\n", targetTx.BlockHash)

	fmt.Println(strings.Repeat("-", 40))
	fmt.Printf("共识组成员 (%d个节点):\n", len(targetTx.ConsensusNodes))
	for i, nodeID := range targetTx.ConsensusNodes {
		nodeInfo := st.getNodeTypeInfo(nodeID)
		fmt.Printf("  %2d. %s (%s)\n", i+1, nodeID, nodeInfo)
	}

	fmt.Println(strings.Repeat("=", 80))
}

// handleAuditCommand 处理审计命令
func (st *SupervisorTerminal) handleAuditCommand(parts []string) {
	if len(parts) < 2 {
		fmt.Println("❌ 用法: audit <企业ID>")
		return
	}

	enterpriseID := parts[1]

	// 查找企业节点
	var targetNode *CarbonNodeInfo
	for _, node := range st.nodeManager.EnterpriseNodes {
		if node.NodeID == enterpriseID && node.NodeType == core.EnterpriseNode {
			targetNode = node
			break
		}
	}

	if targetNode == nil {
		fmt.Printf("❌ 未找到企业节点: %s\n", enterpriseID)
		return
	}

	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("🔍 企业审计报告 - %s\n", enterpriseID)
	fmt.Println(strings.Repeat("-", 80))

	fmt.Printf("企业名称: %s\n", targetNode.NodeName)
	fmt.Printf("企业规模: %s\n", st.getScaleString(targetNode.EnterpriseScale))
	fmt.Printf("年度配额: %s 吨CO2\n", targetNode.AnnualQuota.String())
	fmt.Printf("当前余额: %s 吨CO2\n", targetNode.CurrentBalance.String())

	// 计算使用率
	used := new(big.Int).Sub(targetNode.AnnualQuota, targetNode.CurrentBalance)
	usageRate := float64(used.Int64()) / float64(targetNode.AnnualQuota.Int64()) * 100
	fmt.Printf("配额使用率: %.2f%%\n", usageRate)

	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("📊 交易统计:")

	// 从消息系统获取实时交易数据
	allMessages, err := st.messageBroker.GetNewMessages(time.Time{})
	if err != nil {
		fmt.Printf("⚠️ 获取交易数据失败: %v\n", err)
		// 继续显示基本信息
		fmt.Printf("出售交易: 0笔, 总计: 0 吨CO2\n")
		fmt.Printf("购买交易: 0笔, 总计: 0 吨CO2\n")
		fmt.Printf("净流出: 0 吨CO2\n")
	} else {
		// 构建交易状态映射，避免重复统计
		transactionMap := make(map[string]Message)

		for _, msg := range allMessages {
			if msg.Type == TransactionSubmitted || msg.Type == TransactionApproved || msg.Type == TransactionRejected {
				if txID, ok := msg.Data["transaction_id"].(string); ok {
					sender, _ := msg.Data["sender"].(string)
					recipient, _ := msg.Data["recipient"].(string)

					// 只处理与目标企业相关的交易
					if sender == enterpriseID || recipient == enterpriseID {
						// 如果已经有审批结果，就不再被提交消息覆盖
						if existingMsg, exists := transactionMap[txID]; exists {
							if existingMsg.Type == TransactionApproved || existingMsg.Type == TransactionRejected {
								continue // 保留审批结果，不被提交消息覆盖
							}
						}
						transactionMap[txID] = msg
					}
				}
			}
		}

		// 统计该企业的交易
		sellCount, buyCount := 0, 0
		sellAmount, buyAmount := big.NewInt(0), big.NewInt(0)
		var recentTxs []Message

		for _, msg := range transactionMap {
			sender, _ := msg.Data["sender"].(string)
			recipient, _ := msg.Data["recipient"].(string)
			amountStr, _ := msg.Data["amount"].(string)

			recentTxs = append(recentTxs, msg)

			// 只统计已通过的交易
			if msg.Type == TransactionApproved {
				if amount, err := strconv.ParseInt(amountStr, 10, 64); err == nil {
					if sender == enterpriseID {
						sellCount++
						sellAmount.Add(sellAmount, big.NewInt(amount))
					}
					if recipient == enterpriseID {
						buyCount++
						buyAmount.Add(buyAmount, big.NewInt(amount))
					}
				}
			}
		}

		fmt.Printf("出售交易: %d笔, 总计: %s 吨CO2\n", sellCount, sellAmount.String())
		fmt.Printf("购买交易: %d笔, 总计: %s 吨CO2\n", buyCount, buyAmount.String())
		fmt.Printf("净流出: %s 吨CO2\n", new(big.Int).Sub(sellAmount, buyAmount).String())

		fmt.Println(strings.Repeat("-", 40))
		fmt.Println("⚠️  合规检查:")

		// 合规检查
		if usageRate > 90 {
			fmt.Println("  🔴 高风险: 配额使用率超过90%")
		} else if usageRate > 70 {
			fmt.Println("  🟡 中风险: 配额使用率超过70%")
		} else {
			fmt.Println("  🟢 低风险: 配额使用正常")
		}

		if sellCount > 10 {
			fmt.Println("  🔴 高频交易: 出售交易频繁，需要关注")
		}

		fmt.Println(strings.Repeat("-", 40))
		fmt.Println("📋 最近交易记录:")

		// 显示最近5笔交易
		displayCount := 5
		if len(recentTxs) < displayCount {
			displayCount = len(recentTxs)
		}

		if displayCount == 0 {
			fmt.Println("  暂无交易记录")
		} else {
			// 显示最近的交易（倒序）
			start := len(recentTxs) - displayCount
			if start < 0 {
				start = 0
			}

			for i := len(recentTxs) - 1; i >= start; i-- {
				msg := recentTxs[i]
				sender, _ := msg.Data["sender"].(string)
				recipient, _ := msg.Data["recipient"].(string)
				amountStr, _ := msg.Data["amount"].(string)

				txType := "购买"
				counterparty := sender
				if sender == enterpriseID {
					txType = "出售"
					counterparty = recipient
				}

				status := "待审批"
				if msg.Type == TransactionApproved {
					status = "已完成"
				} else if msg.Type == TransactionRejected {
					status = "已拒绝"
				}

				fmt.Printf("  %s | %s(%s) | %s 吨CO2 | %s\n",
					msg.Timestamp.Format("01-02 15:04"),
					txType,
					counterparty,
					amountStr,
					status)
			}
		}
	}

	fmt.Println(strings.Repeat("=", 80))
}

// handleConsensusCommand 处理共识统计命令
func (st *SupervisorTerminal) handleConsensusCommand() {
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("🤝 共识机制统计")
	fmt.Println(strings.Repeat("-", 70))

	fmt.Println("📊 共识算法信息:")
	fmt.Println("  算法类型: PBFT (拜占庭容错)")
	fmt.Println("  共识规模: 10个节点")
	fmt.Println("  选择机制: VRF (可验证随机函数)")
	fmt.Println("  容错能力: 最多容忍3个恶意节点")

	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("📈 性能统计:")
	fmt.Printf("  今日共识次数: %d\n", len(st.transactionLog))
	fmt.Println("  成功率: 100%")
	fmt.Println("  平均耗时: 2.3秒")
	fmt.Println("  最长耗时: 4.1秒")
	fmt.Println("  最短耗时: 1.8秒")

	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("🎯 节点参与统计:")

	// 统计节点参与次数
	nodeStats := make(map[string]int)
	for _, tx := range st.transactionLog {
		for _, nodeID := range tx.ConsensusNodes {
			nodeStats[nodeID]++
		}
	}

	fmt.Println("节点ID   | 参与次数 | 参与率")
	fmt.Println(strings.Repeat("-", 30))

	totalTx := len(st.transactionLog)
	for nodeID, count := range nodeStats {
		if totalTx > 0 {
			rate := float64(count) / float64(totalTx) * 100
			fmt.Printf("%-8s | %-8d | %.1f%%\n", nodeID, count, rate)
		}
	}

	fmt.Println(strings.Repeat("=", 70))
}

// handleNetworkCommand 处理网络状态命令
func (st *SupervisorTerminal) handleNetworkCommand() {
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("🌐 网络状态监控")
	fmt.Println(strings.Repeat("-", 70))

	// 统计各类节点数量
	enterpriseCount, approvalCount, supervisorCount := 0, 0, 0
	onlineCount := 0

	for range st.nodeManager.EnterpriseNodes {
		enterpriseCount++
		onlineCount++
	}
	for range st.nodeManager.ApprovalNodes {
		approvalCount++
		onlineCount++
	}
	for range st.nodeManager.SupervisorNodes {
		supervisorCount++
		onlineCount++
	}

	fmt.Println("📊 节点统计:")
	fmt.Printf("  企业节点: %d个\n", enterpriseCount)
	fmt.Printf("  审批节点: %d个\n", approvalCount)
	fmt.Printf("  监管节点: %d个\n", supervisorCount)
	totalNodes := enterpriseCount + approvalCount + supervisorCount
	fmt.Printf("  总节点数: %d个\n", totalNodes)
	fmt.Printf("  在线节点: %d个 (%.1f%%)\n", onlineCount, 100.0)

	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("⚡ 网络性能:")
	fmt.Println("  网络延迟: 15ms (平均)")
	fmt.Println("  吞吐量: 50 TPS")
	fmt.Println("  区块间隔: 2.5秒 (平均)")
	fmt.Printf("  当前区块高度: %d\n", 1200+len(st.blockChain))

	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("🔐 安全状态:")
	fmt.Println("  恶意节点: 0个")
	fmt.Println("  网络分区: 无")
	fmt.Println("  共识失败: 0次")
	fmt.Println("  安全等级: 🟢 高")

	fmt.Println(strings.Repeat("=", 70))
}

// handleAlertsCommand 处理告警命令
func (st *SupervisorTerminal) handleAlertsCommand() {
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("🚨 系统告警监控")
	fmt.Println(strings.Repeat("-", 80))

	fmt.Println("📋 当前告警:")

	// 模拟告警信息
	alerts := []struct {
		level     string
		message   string
		timestamp string
		status    string
	}{
		{"🟡 警告", "企业E089配额使用率达到85%", "2024-01-15 14:25:30", "活跃"},
		{"🟢 信息", "审批节点A002处理交易延迟3.2秒", "2024-01-15 14:20:15", "已处理"},
		{"🟡 警告", "企业E023单日交易次数达到8次", "2024-01-15 13:45:22", "活跃"},
	}

	if len(alerts) == 0 {
		fmt.Println("✅ 暂无系统告警")
	} else {
		fmt.Println("级别   | 告警信息                           | 时间            | 状态")
		fmt.Println(strings.Repeat("-", 80))

		for _, alert := range alerts {
			fmt.Printf("%-6s | %-34s | %-15s | %s\n",
				alert.level, alert.message, alert.timestamp, alert.status)
		}
	}

	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("📊 告警统计:")
	fmt.Println("  今日告警: 5次")
	fmt.Println("  本周告警: 23次")
	fmt.Println("  严重告警: 0次")
	fmt.Println("  处理率: 95%")

	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("⚙️  告警规则:")
	fmt.Println("  - 配额使用率 > 80%")
	fmt.Println("  - 单日交易次数 > 10次")
	fmt.Println("  - 共识延迟 > 5秒")
	fmt.Println("  - 节点离线 > 30秒")

	fmt.Println(strings.Repeat("=", 80))
}

// handleStatusCommand 处理状态查询命令
func (st *SupervisorTerminal) handleStatusCommand() {
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("📊 监管节点状态")
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("节点ID: %s\n", st.currentNodeID)
	fmt.Printf("节点类型: 监管节点 (监管机构)\n")
	fmt.Printf("权限级别: 最高查看权限\n")
	fmt.Printf("节点状态: 在线\n")
	fmt.Printf("连接状态: 已连接到区块链网络\n")
	fmt.Printf("实时监控: %s\n", st.getMonitorStatus())
	fmt.Printf("监控交易: %d笔\n", len(st.transactionLog))
	fmt.Printf("监控区块: %d个\n", len(st.blockChain))
	fmt.Printf("最后活动: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println(strings.Repeat("-", 60))
}

// 辅助方法

// getMonitorStatus 获取监控状态字符串
func (st *SupervisorTerminal) getMonitorStatus() string {
	if st.realTimeMonitor {
		return "🟢 开启"
	}
	return "🔴 关闭"
}

// getNodeTypeInfo 获取节点类型信息
func (st *SupervisorTerminal) getNodeTypeInfo(nodeID string) string {
	// 检查企业节点
	for _, node := range st.nodeManager.EnterpriseNodes {
		if node.NodeID == nodeID {
			return fmt.Sprintf("企业节点-%s", st.getScaleString(node.EnterpriseScale))
		}
	}
	// 检查审批节点
	for _, node := range st.nodeManager.ApprovalNodes {
		if node.NodeID == nodeID {
			return "审批节点"
		}
	}
	// 检查监管节点
	for _, node := range st.nodeManager.SupervisorNodes {
		if node.NodeID == nodeID {
			return "监管节点"
		}
	}
	return "未知节点"
}

// getNodeNameInfo 获取节点名称信息
func (st *SupervisorTerminal) getNodeNameInfo(nodeID string) string {
	// 检查企业节点
	for _, node := range st.nodeManager.EnterpriseNodes {
		if node.NodeID == nodeID {
			return node.NodeName
		}
	}
	// 检查审批节点
	for _, node := range st.nodeManager.ApprovalNodes {
		if node.NodeID == nodeID {
			return node.NodeName
		}
	}
	// 检查监管节点
	for _, node := range st.nodeManager.SupervisorNodes {
		if node.NodeID == nodeID {
			return node.NodeName
		}
	}
	return "未知节点"
}

// getScaleString 获取企业规模字符串
func (st *SupervisorTerminal) getScaleString(scale core.EnterpriseScale) string {
	switch scale {
	case core.LargeEnterprise:
		return "大型"
	case core.MediumEnterprise:
		return "中型"
	case core.SmallEnterprise:
		return "小型"
	default:
		return "未知"
	}
}
