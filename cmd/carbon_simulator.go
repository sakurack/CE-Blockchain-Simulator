// 碳积分市场模拟器启动程序
// Carbon Credit Market Simulator Launcher

package main

import (
	"blockEmulator/simulator"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

func main() {
	// 命令行参数
	var (
		outputDir = flag.String("output", "./simulation_output", "输出目录")
		days      = flag.Int("days", 365, "模拟天数")
		points    = flag.Int("points", 20, "数据采集点数量")
	)
	flag.Parse()

	// 创建输出目录
	timestamp := time.Now().Format("20060102_150405")
	fullOutputDir := filepath.Join(*outputDir, fmt.Sprintf("simulation_%s", timestamp))

	// 创建模拟器
	simulator := simulator.NewCarbonMarketSimulator(fullOutputDir)
	simulator.SimulationDays = *days
	simulator.DataPoints = *points

	fmt.Println("🌱 碳积分市场模拟器")
	fmt.Println("===========================================")
	fmt.Printf("模拟天数: %d天\n", *days)
	fmt.Printf("数据采集点: %d个\n", *points)
	fmt.Printf("输出目录: %s\n", fullOutputDir)
	fmt.Println("===========================================")

	// 初始化模拟器
	if err := simulator.Initialize(); err != nil {
		log.Fatalf("初始化模拟器失败: %v", err)
	}

	// 运行模拟
	startTime := time.Now()
	if err := simulator.RunSimulation(); err != nil {
		log.Fatalf("运行模拟失败: %v", err)
	}
	duration := time.Since(startTime)

	// 导出数据
	if err := simulator.ExportToCSV(); err != nil {
		log.Fatalf("导出CSV数据失败: %v", err)
	}

	// 生成报告
	if err := simulator.GenerateReport(); err != nil {
		log.Fatalf("生成报告失败: %v", err)
	}

	fmt.Println("\n🎉 模拟完成！")
	fmt.Printf("⏱️  总耗时: %v\n", duration)
	fmt.Printf("📁 输出目录: %s\n", fullOutputDir)
	fmt.Println("\n生成的文件:")

	// 列出生成的文件
	files, _ := os.ReadDir(fullOutputDir)
	for _, file := range files {
		fmt.Printf("  - %s\n", file.Name())
	}

	fmt.Println("\n📊 可以使用这些CSV文件进行数据分析和绘制碳排放曲线图表")
}
