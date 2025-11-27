// 碳市场模拟器 - 独立CSV数据输出模块
// Carbon Market Simulator - Independent CSV Data Output Module

package simulator

import (
	"blockEmulator/core"
	"encoding/csv"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// 市场模拟器
type CarbonMarketSimulator struct {
	// 模拟配置
	SimulationDays   int                     // 模拟天数 (365)
	DataPoints       int                     // 数据采集点数量 (20)
	ThresholdConfigs []*core.ThresholdConfig // 8种阈值配置

	// 企业信息
	Enterprises []*EnterpriseData // 企业数据

	// 模拟结果
	SimulationResults map[int][]*DailyData // [配置ID][日期]数据

	// 输出配置
	OutputDir string // 输出目录

	// 随机数生成器
	randGen *rand.Rand
}

// 企业数据
type EnterpriseData struct {
	NodeID          string               // 节点ID (E001-E100)
	NodeName        string               // 企业名称
	Scale           core.EnterpriseScale // 企业规模
	IndustryType    string               // 行业类型
	AnnualQuota     *big.Int             // 年度配额
	CurrentBalance  *big.Int             // 当前余额
	MonthlyEmission *big.Int             // 月平均排放
	TradingActivity float64              // 交易活跃度 (0-1)
}

// 每日数据
type DailyData struct {
	Day                    int     // 模拟天数
	Date                   string  // 日期
	ConfigID               int     // 配置ID
	ConfigName             string  // 配置名称
	TotalTransactions      int     // 总交易数
	SuccessfulTransactions int     // 成功交易数
	RejectedTransactions   int     // 被拒绝交易数
	TotalCarbonTraded      int64   // 总交易碳积分量
	TotalCarbonBalance     int64   // 总剩余碳积分
	AveragePrice           float64 // 平均交易价格
	MarketActivity         float64 // 市场活跃度
	ComplianceRate         float64 // 合规率
	ThresholdViolations    int     // 阈值违规次数
}

// 创建市场模拟器
func NewCarbonMarketSimulator(outputDir string) *CarbonMarketSimulator {
	return &CarbonMarketSimulator{
		SimulationDays:    365,
		DataPoints:        20,
		ThresholdConfigs:  make([]*core.ThresholdConfig, 0, 8),
		Enterprises:       make([]*EnterpriseData, 0, 100),
		SimulationResults: make(map[int][]*DailyData),
		OutputDir:         outputDir,
		randGen:           rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// 初始化模拟器
func (cms *CarbonMarketSimulator) Initialize() error {
	fmt.Println("🚀 初始化碳市场模拟器...")

	// 创建输出目录
	if err := os.MkdirAll(cms.OutputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 初始化8种阈值配置
	cms.initializeThresholdConfigs()

	// 初始化100个企业
	cms.initializeEnterprises()

	fmt.Printf("✅ 模拟器初始化完成：%d个企业，%d种配置场景\n",
		len(cms.Enterprises), len(cms.ThresholdConfigs))

	return nil
}

// 初始化阈值配置
func (cms *CarbonMarketSimulator) initializeThresholdConfigs() {
	for i := 1; i <= 8; i++ {
		config, _ := core.GetThresholdConfig(i)
		cms.ThresholdConfigs = append(cms.ThresholdConfigs, config)
	}
}

// 初始化企业数据
func (cms *CarbonMarketSimulator) initializeEnterprises() {
	industryTypes := []string{
		"钢铁", "化工", "水泥", "电力", "石化", "造纸", "有色金属", "建材",
		"纺织", "食品", "制药", "汽车", "电子", "机械", "航空", "船舶",
	}

	for i := 1; i <= 100; i++ {
		nodeID := fmt.Sprintf("E%03d", i)
		nodeName := fmt.Sprintf("企业%03d", i)
		industryType := industryTypes[i%len(industryTypes)]

		// 确定企业规模
		var scale core.EnterpriseScale
		if i <= 20 {
			scale = core.LargeEnterprise
		} else if i <= 50 {
			scale = core.MediumEnterprise
		} else {
			scale = core.SmallEnterprise
		}

		// 生成年度配额
		quota := cms.generateAnnualQuota(scale, i)
		monthlyEmission := new(big.Int).Div(quota, big.NewInt(12))

		// 生成交易活跃度
		activity := cms.generateTradingActivity(scale)

		enterprise := &EnterpriseData{
			NodeID:          nodeID,
			NodeName:        nodeName,
			Scale:           scale,
			IndustryType:    industryType,
			AnnualQuota:     quota,
			CurrentBalance:  new(big.Int).Set(quota),
			MonthlyEmission: monthlyEmission,
			TradingActivity: activity,
		}

		cms.Enterprises = append(cms.Enterprises, enterprise)
	}
}

// 生成年度配额
func (cms *CarbonMarketSimulator) generateAnnualQuota(scale core.EnterpriseScale, nodeIndex int) *big.Int {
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
	hash := int64(nodeIndex)*97 + int64(nodeIndex*nodeIndex)*13
	quotaOffset := hash % diff

	// 添加节点索引确保唯一性
	quota := minQuota + quotaOffset + int64(nodeIndex)

	// 如果超出范围，使用模运算保持在范围内
	if quota > maxQuota {
		quota = minQuota + ((quota - minQuota) % diff)
	}

	return big.NewInt(quota)
}

// 生成交易活跃度
func (cms *CarbonMarketSimulator) generateTradingActivity(scale core.EnterpriseScale) float64 {
	// 大型企业更活跃
	switch scale {
	case core.LargeEnterprise:
		return 0.6 + cms.randGen.Float64()*0.3 // 0.6-0.9
	case core.MediumEnterprise:
		return 0.3 + cms.randGen.Float64()*0.4 // 0.3-0.7
	case core.SmallEnterprise:
		return 0.1 + cms.randGen.Float64()*0.3 // 0.1-0.4
	}
	return 0.5
}

// 运行365天模拟
func (cms *CarbonMarketSimulator) RunSimulation() error {
	fmt.Println("🔄 开始365天市场模拟...")

	for configID, config := range cms.ThresholdConfigs {
		configID++ // 配置ID从1开始

		fmt.Printf("  正在模拟配置场景 %d: %s\n", configID, core.GetScenarioName(configID))

		// 重置企业数据
		cms.resetEnterpriseData()

		// 运行单个配置的模拟
		dailyResults := cms.runSingleConfigSimulation(config)

		// 保存结果
		cms.SimulationResults[configID] = dailyResults
	}

	fmt.Println("✅ 365天模拟完成")
	return nil
}

// 重置企业数据
func (cms *CarbonMarketSimulator) resetEnterpriseData() {
	for _, enterprise := range cms.Enterprises {
		enterprise.CurrentBalance = new(big.Int).Set(enterprise.AnnualQuota)
	}
}

// 运行单个配置的模拟
func (cms *CarbonMarketSimulator) runSingleConfigSimulation(config *core.ThresholdConfig) []*DailyData {
	var results []*DailyData

	// 计算采样间隔（365天采集20个点）
	sampleInterval := cms.SimulationDays / cms.DataPoints

	for day := 1; day <= cms.SimulationDays; day++ {
		// 模拟一天的交易
		dailyData := cms.simulateDailyTrading(day, config)

		// 检查是否需要采样
		if day%sampleInterval == 0 || day == cms.SimulationDays {
			results = append(results, dailyData)
		}
	}

	return results
}

// 模拟每日交易
func (cms *CarbonMarketSimulator) simulateDailyTrading(day int, config *core.ThresholdConfig) *DailyData {
	dailyData := &DailyData{
		Day:        day,
		Date:       time.Now().AddDate(0, 0, day-1).Format("2006-01-02"),
		ConfigID:   config.ScenarioID,
		ConfigName: core.GetScenarioName(config.ScenarioID),
	}

	// 生成随机交易
	numTransactions := cms.generateDailyTransactionCount()

	for i := 0; i < numTransactions; i++ {
		success := cms.simulateRandomTransaction(config)

		dailyData.TotalTransactions++
		if success {
			dailyData.SuccessfulTransactions++
		} else {
			dailyData.RejectedTransactions++
		}
	}

	// 计算统计数据
	cms.calculateDailyStatistics(dailyData)

	return dailyData
}

// 生成每日交易数量
func (cms *CarbonMarketSimulator) generateDailyTransactionCount() int {
	// 基础交易数量 + 随机波动
	base := 10 + cms.randGen.Intn(20) // 10-30笔交易
	return base
}

// 模拟随机交易
func (cms *CarbonMarketSimulator) simulateRandomTransaction(config *core.ThresholdConfig) bool {
	// 随机选择买卖双方
	senderIdx := cms.randGen.Intn(len(cms.Enterprises))
	recipientIdx := cms.randGen.Intn(len(cms.Enterprises))

	if senderIdx == recipientIdx {
		return false // 不能自己和自己交易
	}

	sender := cms.Enterprises[senderIdx]
	recipient := cms.Enterprises[recipientIdx]

	// 生成交易数量（基于发送方月排放量的比例）
	maxAmount := sender.MonthlyEmission.Int64() * int64(config.SingleTxLimitPercent) / 100
	if maxAmount <= 0 {
		maxAmount = 100
	}

	amount := cms.randGen.Int63n(maxAmount) + 1
	carbonAmount := big.NewInt(amount)

	// 检查余额
	if sender.CurrentBalance.Cmp(carbonAmount) < 0 {
		return false // 余额不足
	}

	// 简化的阈值检查
	if amount > maxAmount {
		return false // 违反单笔限额
	}

	// 模拟交易活跃度影响
	if cms.randGen.Float64() > sender.TradingActivity {
		return false // 企业不够活跃
	}

	// 执行交易
	sender.CurrentBalance.Sub(sender.CurrentBalance, carbonAmount)
	recipient.CurrentBalance.Add(recipient.CurrentBalance, carbonAmount)

	return true
}

// 计算每日统计数据
func (cms *CarbonMarketSimulator) calculateDailyStatistics(dailyData *DailyData) {
	var totalBalance int64
	var totalQuota int64

	for _, enterprise := range cms.Enterprises {
		totalBalance += enterprise.CurrentBalance.Int64()
		totalQuota += enterprise.AnnualQuota.Int64()
	}

	dailyData.TotalCarbonBalance = totalBalance
	dailyData.TotalCarbonTraded = totalQuota - totalBalance

	// 计算合规率
	if dailyData.TotalTransactions > 0 {
		dailyData.ComplianceRate = float64(dailyData.SuccessfulTransactions) / float64(dailyData.TotalTransactions) * 100
	}

	// 计算市场活跃度
	dailyData.MarketActivity = float64(dailyData.TotalTransactions) / 100.0 // 基于企业数量标准化

	// 模拟平均价格
	dailyData.AveragePrice = 50.0 + cms.randGen.Float64()*20.0 // 50-70元/吨

	// 阈值违规次数
	dailyData.ThresholdViolations = dailyData.RejectedTransactions
}

// 导出CSV数据
func (cms *CarbonMarketSimulator) ExportToCSV() error {
	fmt.Println("📊 正在导出CSV数据...")

	// 导出综合数据
	if err := cms.exportComprehensiveData(); err != nil {
		return fmt.Errorf("导出综合数据失败: %v", err)
	}

	// 导出各配置场景的详细数据
	for configID, results := range cms.SimulationResults {
		if err := cms.exportConfigData(configID, results); err != nil {
			return fmt.Errorf("导出配置 %d 数据失败: %v", configID, err)
		}
	}

	// 导出企业信息
	if err := cms.exportEnterpriseData(); err != nil {
		return fmt.Errorf("导出企业数据失败: %v", err)
	}

	fmt.Printf("✅ CSV数据导出完成，输出目录: %s\n", cms.OutputDir)
	return nil
}

// 导出综合数据
func (cms *CarbonMarketSimulator) exportComprehensiveData() error {
	filename := filepath.Join(cms.OutputDir, "carbon_emission_curves.csv")
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入表头
	header := []string{"Day", "Date"}
	for i := 1; i <= 8; i++ {
		configName := core.GetScenarioName(i)
		header = append(header, fmt.Sprintf("Config%d_%s_Balance", i, configName))
		header = append(header, fmt.Sprintf("Config%d_%s_Traded", i, configName))
		header = append(header, fmt.Sprintf("Config%d_%s_Transactions", i, configName))
	}

	if err := writer.Write(header); err != nil {
		return err
	}

	// 写入数据行
	maxDataPoints := 0
	for _, results := range cms.SimulationResults {
		if len(results) > maxDataPoints {
			maxDataPoints = len(results)
		}
	}

	for i := 0; i < maxDataPoints; i++ {
		var row []string

		// 获取第一个配置的日期作为基准
		firstConfig := cms.SimulationResults[1]
		if i < len(firstConfig) {
			row = append(row, strconv.Itoa(firstConfig[i].Day))
			row = append(row, firstConfig[i].Date)
		} else {
			row = append(row, "", "")
		}

		// 添加各配置的数据
		for configID := 1; configID <= 8; configID++ {
			results := cms.SimulationResults[configID]
			if i < len(results) {
				data := results[i]
				row = append(row, strconv.FormatInt(data.TotalCarbonBalance, 10))
				row = append(row, strconv.FormatInt(data.TotalCarbonTraded, 10))
				row = append(row, strconv.Itoa(data.TotalTransactions))
			} else {
				row = append(row, "", "", "")
			}
		}

		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

// 导出单个配置的详细数据
func (cms *CarbonMarketSimulator) exportConfigData(configID int, results []*DailyData) error {
	configName := core.GetScenarioName(configID)
	filename := filepath.Join(cms.OutputDir, fmt.Sprintf("config_%d_%s_details.csv", configID, configName))

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入表头
	header := []string{
		"Day", "Date", "ConfigID", "ConfigName",
		"TotalTransactions", "SuccessfulTransactions", "RejectedTransactions",
		"TotalCarbonTraded", "TotalCarbonBalance", "AveragePrice",
		"MarketActivity", "ComplianceRate", "ThresholdViolations",
	}

	if err := writer.Write(header); err != nil {
		return err
	}

	// 写入数据
	for _, data := range results {
		row := []string{
			strconv.Itoa(data.Day),
			data.Date,
			strconv.Itoa(data.ConfigID),
			data.ConfigName,
			strconv.Itoa(data.TotalTransactions),
			strconv.Itoa(data.SuccessfulTransactions),
			strconv.Itoa(data.RejectedTransactions),
			strconv.FormatInt(data.TotalCarbonTraded, 10),
			strconv.FormatInt(data.TotalCarbonBalance, 10),
			fmt.Sprintf("%.2f", data.AveragePrice),
			fmt.Sprintf("%.3f", data.MarketActivity),
			fmt.Sprintf("%.2f", data.ComplianceRate),
			strconv.Itoa(data.ThresholdViolations),
		}

		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

// 导出企业数据
func (cms *CarbonMarketSimulator) exportEnterpriseData() error {
	filename := filepath.Join(cms.OutputDir, "enterprise_carbon_quotas.csv")
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入表头
	header := []string{
		"NodeID", "NodeName", "Scale", "IndustryType",
		"AnnualQuota", "MonthlyEmission", "TradingActivity",
	}

	if err := writer.Write(header); err != nil {
		return err
	}

	// 企业规模映射
	scaleMap := map[core.EnterpriseScale]string{
		core.LargeEnterprise:  "Large",
		core.MediumEnterprise: "Medium",
		core.SmallEnterprise:  "Small",
	}

	// 写入企业数据
	for _, enterprise := range cms.Enterprises {
		row := []string{
			enterprise.NodeID,
			enterprise.NodeName,
			scaleMap[enterprise.Scale],
			enterprise.IndustryType,
			enterprise.AnnualQuota.String(),
			enterprise.MonthlyEmission.String(),
			fmt.Sprintf("%.3f", enterprise.TradingActivity),
		}

		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

// 生成模拟报告
func (cms *CarbonMarketSimulator) GenerateReport() error {
	filename := filepath.Join(cms.OutputDir, "simulation_report.txt")
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Fprintln(file, "基于区块链的企业碳积分交易系统 - 模拟报告")
	fmt.Fprintln(file, "======================================================")
	fmt.Fprintf(file, "生成时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(file, "模拟天数: %d天\n", cms.SimulationDays)
	fmt.Fprintf(file, "数据采集点: %d个\n", cms.DataPoints)
	fmt.Fprintf(file, "企业节点数: %d个\n", len(cms.Enterprises))
	fmt.Fprintf(file, "配置场景数: %d种\n", len(cms.ThresholdConfigs))
	fmt.Fprintln(file, "")

	// 配置场景汇总
	fmt.Fprintln(file, "配置场景汇总:")
	fmt.Fprintln(file, "------------------------------------------------------")
	for i, config := range cms.ThresholdConfigs {
		fmt.Fprintf(file, "场景%d: %s\n", i+1, core.GetScenarioName(config.ScenarioID))
		fmt.Fprintf(file, "  - 单笔交易额度限制: %d%%\n", config.SingleTxLimitPercent)
		fmt.Fprintf(file, "  - 日交易频率限制: %d笔/天\n", config.DailyTxFrequencyLimit)
		fmt.Fprintf(file, "  - 市场熔断阈值: %d%%\n", config.MarketHaltThresholdPercent)
		fmt.Fprintln(file, "")
	}

	// 企业分布统计
	fmt.Fprintln(file, "企业分布统计:")
	fmt.Fprintln(file, "------------------------------------------------------")
	largeCount, mediumCount, smallCount := 0, 0, 0
	var totalQuota int64

	for _, enterprise := range cms.Enterprises {
		totalQuota += enterprise.AnnualQuota.Int64()
		switch enterprise.Scale {
		case core.LargeEnterprise:
			largeCount++
		case core.MediumEnterprise:
			mediumCount++
		case core.SmallEnterprise:
			smallCount++
		}
	}

	fmt.Fprintf(file, "大型企业: %d个\n", largeCount)
	fmt.Fprintf(file, "中型企业: %d个\n", mediumCount)
	fmt.Fprintf(file, "小型企业: %d个\n", smallCount)
	fmt.Fprintf(file, "总配额: %d吨CO2\n", totalQuota)
	fmt.Fprintln(file, "")

	fmt.Fprintln(file, "文件说明:")
	fmt.Fprintln(file, "------------------------------------------------------")
	fmt.Fprintln(file, "- carbon_emission_curves.csv: 8条碳排放变化曲线数据")
	fmt.Fprintln(file, "- config_X_*_details.csv: 各配置场景的详细交易数据")
	fmt.Fprintln(file, "- enterprise_carbon_quotas.csv: 企业配额分配信息")
	fmt.Fprintln(file, "- simulation_report.txt: 本报告文件")

	return nil
}
