package main

import (
	"fmt"
	"os"
)

var version = "2.0.0"

const helpText = `ai-switch - AI 助手多账号切换工具

用法:
  ai-switch               # 打开交互式 TUI 菜单
  ai-switch status        # 显示当前详细状态（含 Codex provider/端点/模型）
  ai-switch status short  # 单行摘要（适合放进 shell prompt 或脚本）
  ai-switch codex         # 快捷切换 Codex 配置
  ai-switch agy           # 切换 AGY 账号（OAuth）或 Gemini API Key 配置
  ai-switch claude        # 快捷切换 Claude Code 配置
  ai-switch grok          # 切换 Grok CLI 中转 / 官方配置
  ai-switch --version     # 显示版本

子命令 (agy, codex, claude, grok):
  <cmd> save              # 保存当前配置为 Profile
  <cmd> switch            # 切换 Profile（默认）
  codex resume            # 跨 Provider 搜索并用当前配置恢复会话
  codex resume --list     # 列出全部项目的未归档 CLI/IDE 会话
  codex resume <ID>       # 用当前配置恢复指定会话
  codex resume <ID> --dry-run  # 预览恢复命令

切换 Codex 至官方 OpenAI 的步骤:
  1. 编辑 ~/.codex/config.toml，注释或删除 model_provider 行
  2. ai-switch codex save  # 以 'official' 命名保存
  3. 下次通过 ai-switch codex 选择 official 即可切换
`

func main() {
	args := os.Args[1:]
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	sub := ""
	if len(args) > 1 {
		sub = args[1]
	}
	switch cmd {
	case "version", "-v", "--version":
		fmt.Println("ai-switch " + version)
		return
	case "help", "h", "-h", "--help":
		fmt.Print(helpText)
		return
	case "status", "s":
		if sub == "short" || sub == "1line" {
			showStatusShort()
		} else {
			showStatus()
		}
		return
	case "codex", "c":
		if sub == "resume" {
			if err := runResume(args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, "错误："+clean(err.Error()))
				os.Exit(1)
			}
			return
		}
	}
	if err := initConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "初始化配置目录失败：", err)
		os.Exit(1)
	}
	switch cmd {
	case "agy", "a":
		if sub == "save" {
			saveAgyProfile()
		} else {
			switchAgyProfile()
		}
	case "codex", "c":
		if sub == "save" {
			saveCodexProfile()
		} else {
			switchCodexProfile()
		}
	case "grok":
		if sub == "save" {
			saveGrokProfile()
		} else {
			switchGrokProfile()
		}
	case "claude":
		if sub == "save" {
			saveClaudeProfile()
		} else {
			switchClaudeProfile()
		}
	default:
		mainMenu()
	}
}

func chooseTool(header string) int {
	return choose(header, []string{"🟣 AGY (Gemini)", "🔵 Codex", "🟢 Claude Code", "⚫ Grok", "🔙 返回"})
}

func mainMenu() {
	for {
		box("🔄 AI Account Switcher", "AGY · Codex · Claude Code 多账号管理")
		showStatus()
		fmt.Println()
		idx := choose("请选择操作", []string{"🔀 切换配置", "💾 保存当前配置", "📋 查看 Profiles", "💬 恢复 Codex 会话", "❌ 退出"})
		fmt.Println()
		switch idx {
		case 0:
			switch chooseTool("切换哪个工具的配置？") {
			case 0:
				switchAgyProfile()
			case 1:
				switchCodexProfile()
			case 2:
				switchClaudeProfile()
			case 3:
				switchGrokProfile()
			}
		case 1:
			switch chooseTool("保存哪个工具的配置？") {
			case 0:
				saveAgyProfile()
			case 1:
				saveCodexProfile()
			case 2:
				saveClaudeProfile()
			case 3:
				saveGrokProfile()
			}
		case 2:
			manageProfiles()
		case 3:
			if err := runResume(nil); err != nil {
				warnf("恢复已取消或未完成: %v", err)
			}
		default:
			dimf("Bye! 👋")
			return
		}
		fmt.Println()
		if !confirm("继续操作?") {
			return
		}
		fmt.Print("\033[H\033[2J")
	}
}
