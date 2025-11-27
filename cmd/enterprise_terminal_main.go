package main

import (
	"fmt"

	"blockEmulator/carbon_system"
	"blockEmulator/params"
)

func main() {
	// 读取配置文件
	params.ReadConfigFile()

	fmt.Println("🚀 启动企业节点终端...")

	// 创建并启动企业节点终端
	terminal := carbon_system.NewEnterpriseTerminal()
	terminal.Start()
}
