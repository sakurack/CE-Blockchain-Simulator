package main

import (
	"blockEmulator/carbon_system"
	"blockEmulator/params"
	"fmt"
	"os"
)

func main() {
	// 设置终端为稳定模式，禁用自动重绘
	fmt.Print("\033[?25l")               // 隐藏光标
	fmt.Print("\033[?7l")                // 禁用自动换行
	defer fmt.Print("\033[?25h\033[?7h") // 恢复设置

	// 清屏并设置光标位置
	fmt.Print("\033[2J\033[H")
	os.Stdout.Sync()

	// 读取配置
	params.ReadConfigFile()

	// 创建并启动企业终端
	terminal := carbon_system.NewEnterpriseTerminal()
	terminal.Start()
}
