// 碳积分系统配置
// Carbon Credit System Configuration

package core

import (
	"encoding/json"
	"fmt"
	"os"
)

// 阈值配置结构
type ThresholdConfig struct {
	// 配置场景ID (1-8)
	ScenarioID int `json:"scenario_id"`

	// 单笔交易限制（百分比，基于月平均排放量）
	SingleTxLimitPercent int `json:"single_tx_limit_percent"`

	// 日交易频率限制（笔/天）
	DailyTxFrequencyLimit int `json:"daily_tx_frequency_limit"`

	// 市场熔断阈值（百分比，基于市场总配额）
	MarketHaltThresholdPercent int `json:"market_halt_threshold_percent"`

	// 其他配置
	CreditValidityDays   int   `json:"credit_validity_days"`   // 积分有效期（天）
	MinTransactionAmount int64 `json:"min_transaction_amount"` // 最小交易数量
	MaxTransactionAmount int64 `json:"max_transaction_amount"` // 最大交易数量
}

// 预定义的8种阈值配置场景
var PredefinedThresholdConfigs = map[int]*ThresholdConfig{
	1: { // 基准场景
		ScenarioID:                 1,
		SingleTxLimitPercent:       200,
		DailyTxFrequencyLimit:      5,
		MarketHaltThresholdPercent: 10,
		CreditValidityDays:         30,
		MinTransactionAmount:       1,
		MaxTransactionAmount:       100000,
	},
	2: { // 宽松额度
		ScenarioID:                 2,
		SingleTxLimitPercent:       300,
		DailyTxFrequencyLimit:      5,
		MarketHaltThresholdPercent: 10,
		CreditValidityDays:         30,
		MinTransactionAmount:       1,
		MaxTransactionAmount:       100000,
	},
	3: { // 严格额度
		ScenarioID:                 3,
		SingleTxLimitPercent:       150,
		DailyTxFrequencyLimit:      5,
		MarketHaltThresholdPercent: 10,
		CreditValidityDays:         30,
		MinTransactionAmount:       1,
		MaxTransactionAmount:       100000,
	},
	4: { // 高频交易
		ScenarioID:                 4,
		SingleTxLimitPercent:       200,
		DailyTxFrequencyLimit:      10,
		MarketHaltThresholdPercent: 10,
		CreditValidityDays:         30,
		MinTransactionAmount:       1,
		MaxTransactionAmount:       100000,
	},
	5: { // 低频交易
		ScenarioID:                 5,
		SingleTxLimitPercent:       200,
		DailyTxFrequencyLimit:      3,
		MarketHaltThresholdPercent: 10,
		CreditValidityDays:         30,
		MinTransactionAmount:       1,
		MaxTransactionAmount:       100000,
	},
	6: { // 宽松熔断
		ScenarioID:                 6,
		SingleTxLimitPercent:       200,
		DailyTxFrequencyLimit:      5,
		MarketHaltThresholdPercent: 20,
		CreditValidityDays:         30,
		MinTransactionAmount:       1,
		MaxTransactionAmount:       100000,
	},
	7: { // 严格熔断
		ScenarioID:                 7,
		SingleTxLimitPercent:       200,
		DailyTxFrequencyLimit:      5,
		MarketHaltThresholdPercent: 5,
		CreditValidityDays:         30,
		MinTransactionAmount:       1,
		MaxTransactionAmount:       100000,
	},
	8: { // 最宽松
		ScenarioID:                 8,
		SingleTxLimitPercent:       300,
		DailyTxFrequencyLimit:      10,
		MarketHaltThresholdPercent: 20,
		CreditValidityDays:         30,
		MinTransactionAmount:       1,
		MaxTransactionAmount:       100000,
	},
}

// 获取阈值配置
func GetThresholdConfig(scenarioID int) (*ThresholdConfig, error) {
	config, exists := PredefinedThresholdConfigs[scenarioID]
	if !exists {
		return nil, fmt.Errorf("阈值配置场景 %d 不存在", scenarioID)
	}

	// 返回配置的副本
	configCopy := *config
	return &configCopy, nil
}

// 显示所有可用的阈值配置
func DisplayAvailableThresholdConfigs() {
	fmt.Println("\n=== 可用的阈值配置场景 ===")
	fmt.Printf("%-4s %-12s %-12s %-12s %-8s\n", "ID", "单笔额度", "日频率", "熔断阈值", "名称")
	fmt.Println("------------------------------------------------------------")

	scenarioNames := map[int]string{
		1: "基准场景",
		2: "宽松额度",
		3: "严格额度",
		4: "高频交易",
		5: "低频交易",
		6: "宽松熔断",
		7: "严格熔断",
		8: "最宽松",
	}

	for i := 1; i <= 8; i++ {
		config := PredefinedThresholdConfigs[i]
		fmt.Printf("%-4d %-12s %-12s %-12s %-8s\n",
			config.ScenarioID,
			fmt.Sprintf("%d%%", config.SingleTxLimitPercent),
			fmt.Sprintf("%d笔/天", config.DailyTxFrequencyLimit),
			fmt.Sprintf("%d%%", config.MarketHaltThresholdPercent),
			scenarioNames[i])
	}
	fmt.Println("------------------------------------------------------------")
}

// 获取配置场景名称
func GetScenarioName(scenarioID int) string {
	scenarioNames := map[int]string{
		1: "基准场景",
		2: "宽松额度",
		3: "严格额度",
		4: "高频交易",
		5: "低频交易",
		6: "宽松熔断",
		7: "严格熔断",
		8: "最宽松",
	}

	if name, exists := scenarioNames[scenarioID]; exists {
		return name
	}
	return "未知场景"
}

// 保存阈值配置到文件
func SaveThresholdConfigToFile(config *ThresholdConfig, filename string) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// 从文件读取阈值配置
func LoadThresholdConfigFromFile(filename string) (*ThresholdConfig, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config ThresholdConfig
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

// 验证阈值配置的有效性
func ValidateThresholdConfig(config *ThresholdConfig) error {
	if config.ScenarioID < 1 || config.ScenarioID > 8 {
		return fmt.Errorf("场景ID必须在1-8之间")
	}

	if config.SingleTxLimitPercent <= 0 || config.SingleTxLimitPercent > 1000 {
		return fmt.Errorf("单笔交易限制百分比必须在1-1000之间")
	}

	if config.DailyTxFrequencyLimit <= 0 || config.DailyTxFrequencyLimit > 100 {
		return fmt.Errorf("日交易频率限制必须在1-100之间")
	}

	if config.MarketHaltThresholdPercent <= 0 || config.MarketHaltThresholdPercent > 100 {
		return fmt.Errorf("市场熔断阈值必须在1-100之间")
	}

	if config.CreditValidityDays <= 0 || config.CreditValidityDays > 365 {
		return fmt.Errorf("积分有效期必须在1-365天之间")
	}

	if config.MinTransactionAmount < 0 {
		return fmt.Errorf("最小交易数量不能为负数")
	}

	if config.MaxTransactionAmount <= config.MinTransactionAmount {
		return fmt.Errorf("最大交易数量必须大于最小交易数量")
	}

	return nil
}
