package carbon_system

import (
	"fmt"
	"os"
	"runtime"
)

// WindowResizeHandler 窗口大小变化处理器
type WindowResizeHandler struct {
	isHandling bool
}

// NewWindowResizeHandler 创建窗口大小变化处理器
func NewWindowResizeHandler() *WindowResizeHandler {
	return &WindowResizeHandler{
		isHandling: false,
	}
}

// StartHandling 开始处理窗口大小变化
func (wrh *WindowResizeHandler) StartHandling() {
	if wrh.isHandling {
		return
	}

	wrh.isHandling = true
	// Windows不支持SIGWINCH，所以这里什么都不做
}

// StopHandling 停止处理窗口大小变化
func (wrh *WindowResizeHandler) StopHandling() {
	wrh.isHandling = false
}

// DisableAutoRedraw 禁用自动重绘
func (wrh *WindowResizeHandler) DisableAutoRedraw() {
	if runtime.GOOS == "windows" {
		// Windows特定的禁用重绘设置
		fmt.Print("\033[?25l") // 隐藏光标
		fmt.Print("\033[?7l")  // 禁用自动换行
		os.Stdout.Sync()
	}
}

// EnableAutoRedraw 启用自动重绘
func (wrh *WindowResizeHandler) EnableAutoRedraw() {
	if runtime.GOOS == "windows" {
		fmt.Print("\033[?25h") // 显示光标
		fmt.Print("\033[?7h")  // 启用自动换行
		os.Stdout.Sync()
	}
}
