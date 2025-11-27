// 碳积分系统终端启动程序
// Carbon Credit System Terminal Launcher

package main

import (
	"blockEmulator/carbon_system"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// 设置日志
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// 处理中断信号
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	// 创建终端界面
	terminal := carbon_system.NewTerminalInterface()

	// 在goroutine中启动终端界面
	go func() {
		if err := terminal.Start(); err != nil {
			log.Fatalf("启动终端界面失败: %v", err)
		}
	}()

	// 等待中断信号
	<-c
	fmt.Println("\n\n收到中断信号，正在关闭系统...")

	// 清理资源
	terminal.NodeManager.Cleanup()

	fmt.Println("系统已安全关闭")
	os.Exit(0)
}
