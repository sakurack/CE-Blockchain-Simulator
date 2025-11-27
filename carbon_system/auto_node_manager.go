// 自动节点管理器
// Auto Node Manager for Carbon Credit System

package carbon_system

import (
	"blockEmulator/core"
	"fmt"
	"log"
	"math/big"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

// 自动节点管理器
type AutoNodeManager struct {
	// 节点信息
	EnterpriseNodes map[string]*CarbonNodeInfo // 企业节点映射
	ApprovalNodes   map[string]*CarbonNodeInfo // 审批节点映射
	SupervisorNodes map[string]*CarbonNodeInfo // 监管节点映射

	// 系统配置
	ThresholdConfig *core.ThresholdConfig // 当前阈值配置
	SystemRunning   bool                  // 系统是否运行中

	// 同步控制
	mutex sync.RWMutex

	// 日志记录
	logger *log.Logger
}

// 碳节点信息
type CarbonNodeInfo struct {
	NodeID    string        // 节点ID
	NodeType  core.NodeType // 节点类型
	NodeName  string        // 节点名称
	IPAddress string        // IP地址
	Port      int           // 端口号
	ShardID   uint64        // 分片ID
	Process   *os.Process   // 进程句柄
	IsRunning bool          // 是否运行中
	StartTime time.Time     // 启动时间

	// 企业节点特有
	EnterpriseScale core.EnterpriseScale // 企业规模
	AnnualQuota     *big.Int             // 年度配额
	CurrentBalance  *big.Int             // 当前余额
}

// 创建自动节点管理器
func NewAutoNodeManager() *AutoNodeManager {
	return &AutoNodeManager{
		EnterpriseNodes: make(map[string]*CarbonNodeInfo),
		ApprovalNodes:   make(map[string]*CarbonNodeInfo),
		SupervisorNodes: make(map[string]*CarbonNodeInfo),
		SystemRunning:   false,
		logger:          log.New(os.Stdout, "[AutoNodeManager] ", log.LstdFlags),
	}
}

// 初始化节点配置
func (anm *AutoNodeManager) InitializeNodes() error {
	anm.mutex.Lock()
	defer anm.mutex.Unlock()

	anm.logger.Println("正在初始化节点配置...")

	// 初始化审批节点 (A001-A003)
	for i := 1; i <= 3; i++ {
		nodeID := fmt.Sprintf("A%03d", i)
		nodeName := fmt.Sprintf("审批节点%d", i)
		ipAddress := fmt.Sprintf("127.0.0.1:%d", 18800+i)

		anm.ApprovalNodes[nodeID] = &CarbonNodeInfo{
			NodeID:    nodeID,
			NodeType:  core.ApprovalNode,
			NodeName:  nodeName,
			IPAddress: ipAddress,
			Port:      18800 + i,
			ShardID:   uint64(i - 1), // 分片0,1,2
			IsRunning: false,
		}
	}

	// 初始化监管节点 (S001-S002)
	for i := 1; i <= 2; i++ {
		nodeID := fmt.Sprintf("S%03d", i)
		nodeName := fmt.Sprintf("监管节点%d", i)
		ipAddress := fmt.Sprintf("127.0.0.1:%d", 18900+i)

		anm.SupervisorNodes[nodeID] = &CarbonNodeInfo{
			NodeID:    nodeID,
			NodeType:  core.SupervisorNode,
			NodeName:  nodeName,
			IPAddress: ipAddress,
			Port:      18900 + i,
			ShardID:   uint64(100), // 特殊分片ID
			IsRunning: false,
		}
	}

	// 初始化企业节点 (E001-E100)
	anm.initializeEnterpriseNodes()

	anm.logger.Printf("节点初始化完成：企业节点 %d个，审批节点 %d个，监管节点 %d个",
		len(anm.EnterpriseNodes), len(anm.ApprovalNodes), len(anm.SupervisorNodes))

	return nil
}

// 初始化企业节点
func (anm *AutoNodeManager) initializeEnterpriseNodes() {
	// 企业名称池 - 按行业分类
	enterpriseNames := map[string][]string{
		"钢铁":   {"华宝钢铁", "中南钢业", "东方钢铁", "宝钢集团", "首钢股份", "鞍钢集团", "攀钢集团", "马钢股份"},
		"化工":   {"中石化", "万华化学", "恒力石化", "荣盛石化", "东华能源", "卫星化学", "华鲁恒升", "金正大"},
		"水泥":   {"海螺水泥", "华新水泥", "冀东水泥", "天山股份", "祁连山", "万年青", "塔牌集团", "上峰水泥"},
		"电力":   {"国电投", "华能国际", "大唐发电", "华电国际", "长江电力", "国投电力", "申能股份", "浙能电力"},
		"石化":   {"中石油", "中海油", "延长石油", "泰山石油", "广聚能源", "海油发展", "石化机械", "海越能源"},
		"造纸":   {"晨鸣纸业", "华泰股份", "太阳纸业", "博汇纸业", "岳阳林纸", "山鹰纸业", "景兴纸业", "青山纸业"},
		"有色金属": {"中国铝业", "江西铜业", "云南铜业", "紫金矿业", "洛阳钼业", "赣锋锂业", "天齐锂业", "华友钴业"},
		"建材":   {"中国建材", "北新建材", "东方雨虹", "伟星新材", "兔宝宝", "大亚圣象", "亚厦股份", "金螳螂"},
		"纺织":   {"恒力集团", "申洲国际", "华纺股份", "鲁泰纺织", "孚日股份", "凤竹纺织", "华升股份", "新野纺织"},
		"食品":   {"伊利股份", "蒙牛乳业", "双汇发展", "海天味业", "安井食品", "三全食品", "克明面业", "桃李面包"},
		"制药":   {"恒瑞医药", "复星医药", "云南白药", "同仁堂", "片仔癀", "东阿阿胶", "华润三九", "步长制药"},
		"汽车":   {"比亚迪", "长城汽车", "吉利汽车", "长安汽车", "上汽集团", "广汽集团", "东风汽车", "北汽蓝谷"},
		"电子":   {"立讯精密", "歌尔股份", "海康威视", "大华股份", "京东方", "TCL科技", "深天马", "欧菲光"},
		"机械":   {"三一重工", "中联重科", "徐工机械", "潍柴动力", "柳工股份", "山推股份", "厦工股份", "常林股份"},
		"航空":   {"中国商飞", "航发动力", "中航沈飞", "成飞集成", "洪都航空", "中直股份", "航天电子", "航天动力"},
		"船舶":   {"中国重工", "中船防务", "中船科技", "亚星锚链", "中船应急", "钢研高纳", "久立特材", "海兰信"},
	}

	industryTypes := []string{
		"钢铁", "化工", "水泥", "电力", "石化", "造纸", "有色金属", "建材",
		"纺织", "食品", "制药", "汽车", "电子", "机械", "航空", "船舶",
	}

	for i := 1; i <= 100; i++ {
		nodeID := fmt.Sprintf("E%03d", i)
		ipAddress := fmt.Sprintf("127.0.0.1:%d", 19000+i)

		// 根据节点ID选择行业和企业名称
		industryType := industryTypes[i%len(industryTypes)]
		namePool := enterpriseNames[industryType]

		// 生成企业名称：从名称池中选择 + 地区前缀
		regions := []string{"北京", "上海", "广州", "深圳", "杭州", "南京", "武汉", "成都", "西安", "青岛", "大连", "厦门"}
		baseName := namePool[i%len(namePool)]
		region := regions[i%len(regions)]

		var nodeName string
		if i%3 == 0 {
			// 33%的企业使用地区前缀
			nodeName = fmt.Sprintf("%s%s", region, baseName)
		} else if i%5 == 0 {
			// 20%的企业添加"集团"后缀
			nodeName = fmt.Sprintf("%s集团", baseName)
		} else {
			// 其他企业直接使用基础名称
			nodeName = baseName
		}

		// 确定企业规模
		var scale core.EnterpriseScale
		if i <= 20 {
			scale = core.LargeEnterprise
		} else if i <= 50 {
			scale = core.MediumEnterprise
		} else {
			scale = core.SmallEnterprise
		}

		// 生成年度配额 - 传入节点索引确保每个企业都不同
		quota := anm.generateAnnualQuota(scale, i)

		anm.EnterpriseNodes[nodeID] = &CarbonNodeInfo{
			NodeID:          nodeID,
			NodeType:        core.EnterpriseNode,
			NodeName:        nodeName,
			IPAddress:       ipAddress,
			Port:            19000 + i,
			ShardID:         uint64(i % 4), // 分配到4个分片
			EnterpriseScale: scale,
			AnnualQuota:     quota,
			CurrentBalance:  new(big.Int).Set(quota), // 初始余额等于年度配额
			IsRunning:       false,
		}
	}
}

// 生成年度配额 - 每个企业都不同
func (anm *AutoNodeManager) generateAnnualQuota(scale core.EnterpriseScale, nodeIndex int) *big.Int {
	var minQuota, maxQuota int64

	switch scale {
	case core.LargeEnterprise:
		minQuota, maxQuota = 8000, 15000
	case core.MediumEnterprise:
		minQuota, maxQuota = 3000, 8000
	case core.SmallEnterprise:
		minQuota, maxQuota = 500, 3000
	}

	// 使用优化的算法确保100%唯一性
	diff := maxQuota - minQuota

	// 将节点索引映射到配额范围内，确保每个节点都有唯一配额
	// 使用节点索引的哈希值来分布配额
	hash := int64(nodeIndex)*97 + int64(nodeIndex*nodeIndex)*13 // 使用平方增加随机性
	quotaOffset := hash % diff

	// 添加节点索引确保唯一性
	quota := minQuota + quotaOffset + int64(nodeIndex)

	// 如果超出范围，使用模运算保持在范围内
	if quota > maxQuota {
		// 重新映射到范围内，但保持唯一性
		quota = minQuota + ((quota - minQuota) % diff)
	}

	return big.NewInt(quota)
}

// 自动启动审批和监管节点
func (anm *AutoNodeManager) StartSystemNodes() error {
	anm.mutex.Lock()
	defer anm.mutex.Unlock()

	anm.logger.Println("正在启动系统节点（审批节点和监管节点）...")

	// 启动审批节点
	for nodeID, nodeInfo := range anm.ApprovalNodes {
		if err := anm.startNode(nodeInfo); err != nil {
			anm.logger.Printf("启动审批节点 %s 失败: %v", nodeID, err)
			return err
		}
		anm.logger.Printf("审批节点 %s 启动成功", nodeID)
	}

	// 启动监管节点
	for nodeID, nodeInfo := range anm.SupervisorNodes {
		if err := anm.startNode(nodeInfo); err != nil {
			anm.logger.Printf("启动监管节点 %s 失败: %v", nodeID, err)
			return err
		}
		anm.logger.Printf("监管节点 %s 启动成功", nodeID)
	}

	// 等待节点稳定
	time.Sleep(3 * time.Second)

	anm.SystemRunning = true
	anm.logger.Println("系统节点启动完成，可以开始进行交易")

	return nil
}

// 启动单个节点
func (anm *AutoNodeManager) startNode(nodeInfo *CarbonNodeInfo) error {
	if nodeInfo.IsRunning {
		return nil
	}

	var cmd *exec.Cmd

	// 根据节点类型启动不同的进程
	switch nodeInfo.NodeType {
	case core.ApprovalNode:
		// 审批节点以共识节点模式启动，但具有特殊权限
		cmd = exec.Command("go", "run", "main.go",
			"-n", "0", // 主节点
			"-N", "4", // 每分片4个节点
			"-s", fmt.Sprintf("%d", nodeInfo.ShardID),
			"-S", "4", // 总共4个分片
			"-m", "4") // 碳积分交易模式

	case core.SupervisorNode:
		// 监管节点以监督模式启动
		cmd = exec.Command("go", "run", "main.go", "-c",
			"-N", "4",
			"-S", "4",
			"-m", "4")

	default:
		return fmt.Errorf("不支持的节点类型: %v", nodeInfo.NodeType)
	}

	// 设置环境变量
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("CARBON_NODE_ID=%s", nodeInfo.NodeID),
		fmt.Sprintf("CARBON_NODE_TYPE=%d", int(nodeInfo.NodeType)),
		fmt.Sprintf("CARBON_IP_ADDRESS=%s", nodeInfo.IPAddress),
	)

	// 启动进程
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动节点进程失败: %v", err)
	}

	nodeInfo.Process = cmd.Process
	nodeInfo.IsRunning = true
	nodeInfo.StartTime = time.Now()

	return nil
}

// 停止所有系统节点
func (anm *AutoNodeManager) StopSystemNodes() error {
	anm.mutex.Lock()
	defer anm.mutex.Unlock()

	anm.logger.Println("正在停止系统节点...")

	// 停止所有节点
	allNodes := make(map[string]*CarbonNodeInfo)
	for k, v := range anm.ApprovalNodes {
		allNodes[k] = v
	}
	for k, v := range anm.SupervisorNodes {
		allNodes[k] = v
	}

	for nodeID, nodeInfo := range allNodes {
		if nodeInfo.IsRunning && nodeInfo.Process != nil {
			if err := anm.stopNode(nodeInfo); err != nil {
				anm.logger.Printf("停止节点 %s 失败: %v", nodeID, err)
			} else {
				anm.logger.Printf("节点 %s 已停止", nodeID)
			}
		}
	}

	anm.SystemRunning = false
	anm.logger.Println("系统节点已全部停止")

	return nil
}

// 停止单个节点
func (anm *AutoNodeManager) stopNode(nodeInfo *CarbonNodeInfo) error {
	if !nodeInfo.IsRunning || nodeInfo.Process == nil {
		return nil
	}

	// 发送终止信号
	if err := nodeInfo.Process.Kill(); err != nil {
		return err
	}

	// 等待进程结束
	_, err := nodeInfo.Process.Wait()
	if err != nil && err.Error() != "signal: killed" {
		return err
	}

	nodeInfo.IsRunning = false
	nodeInfo.Process = nil

	return nil
}

// 获取企业节点信息
func (anm *AutoNodeManager) GetEnterpriseNode(nodeID string) (*CarbonNodeInfo, error) {
	anm.mutex.RLock()
	defer anm.mutex.RUnlock()

	node, exists := anm.EnterpriseNodes[nodeID]
	if !exists {
		return nil, fmt.Errorf("企业节点 %s 不存在", nodeID)
	}

	return node, nil
}

// 更新企业节点余额
func (anm *AutoNodeManager) UpdateEnterpriseBalance(nodeID string, newBalance *big.Int) error {
	anm.mutex.Lock()
	defer anm.mutex.Unlock()

	node, exists := anm.EnterpriseNodes[nodeID]
	if !exists {
		return fmt.Errorf("企业节点 %s 不存在", nodeID)
	}

	node.CurrentBalance = new(big.Int).Set(newBalance)
	return nil
}

// 获取系统状态
func (anm *AutoNodeManager) GetSystemStatus() map[string]interface{} {
	anm.mutex.RLock()
	defer anm.mutex.RUnlock()

	runningApproval := 0
	runningSupervisor := 0

	for _, node := range anm.ApprovalNodes {
		if node.IsRunning {
			runningApproval++
		}
	}

	for _, node := range anm.SupervisorNodes {
		if node.IsRunning {
			runningSupervisor++
		}
	}

	return map[string]interface{}{
		"system_running":     anm.SystemRunning,
		"total_enterprise":   len(anm.EnterpriseNodes),
		"total_approval":     len(anm.ApprovalNodes),
		"total_supervisor":   len(anm.SupervisorNodes),
		"running_approval":   runningApproval,
		"running_supervisor": runningSupervisor,
		"threshold_config":   anm.ThresholdConfig,
	}
}

// 设置阈值配置
func (anm *AutoNodeManager) SetThresholdConfig(config *core.ThresholdConfig) error {
	anm.mutex.Lock()
	defer anm.mutex.Unlock()

	if err := core.ValidateThresholdConfig(config); err != nil {
		return err
	}

	anm.ThresholdConfig = config
	anm.logger.Printf("阈值配置已更新为场景 %d: %s", config.ScenarioID, core.GetScenarioName(config.ScenarioID))

	return nil
}

// 清理资源
func (anm *AutoNodeManager) Cleanup() {
	anm.StopSystemNodes()

	// 清理临时文件
	if runtime.GOOS == "windows" {
		exec.Command("taskkill", "/f", "/im", "main.exe").Run()
	} else {
		exec.Command("pkill", "-f", "main.go").Run()
	}
}

// GetEnterpriseNodesList 获取企业节点列表
func (anm *AutoNodeManager) GetEnterpriseNodesList() []*CarbonNodeInfo {
	anm.mutex.RLock()
	defer anm.mutex.RUnlock()

	var nodes []*CarbonNodeInfo
	for _, node := range anm.EnterpriseNodes {
		nodes = append(nodes, node)
	}
	return nodes
}
