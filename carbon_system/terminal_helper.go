package carbon_system

import (
	"fmt"
	"os"
	"strings"
)

// TerminalHelper 终端输出助手
type TerminalHelper struct{}

// NewTerminalHelper 创建终端助手
func NewTerminalHelper() *TerminalHelper {
	return &TerminalHelper{}
}

// ClearScreen 清屏
func (th *TerminalHelper) ClearScreen() {
	fmt.Print("\033[2J\033[H") // ANSI清屏命令
	os.Stdout.Sync()
}

// PrintSeparator 打印分隔线
func (th *TerminalHelper) PrintSeparator(char string, length int) {
	os.Stdout.Sync()
	fmt.Println(strings.Repeat(char, length))
	os.Stdout.Sync()
}

// PrintHeader 打印标题
func (th *TerminalHelper) PrintHeader(title string, width int) {
	os.Stdout.Sync()
	fmt.Println()
	th.PrintSeparator("=", width)
	fmt.Println(title)
	th.PrintSeparator("-", width)
	os.Stdout.Sync()
}

// PrintTable 打印表格
func (th *TerminalHelper) PrintTable(headers []string, rows [][]string, width int) {
	os.Stdout.Sync()

	// 打印表头
	headerLine := strings.Join(headers, " | ")
	fmt.Println(headerLine)
	th.PrintSeparator("-", width)

	// 打印数据行
	for _, row := range rows {
		if len(row) == len(headers) {
			rowLine := strings.Join(row, " | ")
			fmt.Println(rowLine)
		}
	}

	th.PrintSeparator("-", width)
	os.Stdout.Sync()
}

// PrintMessage 打印消息
func (th *TerminalHelper) PrintMessage(message string) {
	os.Stdout.Sync()
	fmt.Println(message)
	os.Stdout.Sync()
}

// PrintError 打印错误消息
func (th *TerminalHelper) PrintError(message string) {
	os.Stdout.Sync()
	fmt.Printf("❌ %s\n", message)
	os.Stdout.Sync()
}

// PrintSuccess 打印成功消息
func (th *TerminalHelper) PrintSuccess(message string) {
	os.Stdout.Sync()
	fmt.Printf("✅ %s\n", message)
	os.Stdout.Sync()
}

// WaitForInput 等待用户输入
func (th *TerminalHelper) WaitForInput(prompt string) {
	os.Stdout.Sync()
	fmt.Print(prompt)
	os.Stdout.Sync()
}
