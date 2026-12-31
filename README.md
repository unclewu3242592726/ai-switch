# ai-switch

在 macOS 上切换 Gemini / AGY、Codex 和 Claude Code 配置，并跨 provider 恢复 Codex 会话。

## 安装

需要 macOS 和 Go 1.23+（`brew install go`）。
项目为单个 Go 二进制，不再依赖 Python 和 gum；交互界面使用 charmbracelet/huh + lipgloss（编译进二进制）。

```bash
./install.sh            # 构建并安装到 ~/.local（--prefix 可自定义，--no-shell 不改 .zshrc）
source "${ZDOTDIR:-$HOME}/.zshrc"
ai-switch --version
```

安装器在 `.zshrc` 加入带起止标记的加载块（自动备份），设置 PATH 和 zsh 补全。

## 使用与补全

```bash
ai-switch                      # 交互菜单
ai-switch codex proxy          # 切换 Codex 中转
ai-switch claude proxy         # 切换 Claude Code 中转
ai-switch codex resume         # 搜索全部 provider、全部项目的未归档 CLI/IDE 会话
ai-switch codex resume --list
ai-switch codex resume <ID> --dry-run
ai-switch codex resume <ID> --model <模型名>
ai-switch codex resume <ID> --cd /新的工作目录
```

输入 `ai-switch co` 后按 Tab 可补成 `codex`；输入 `ai-switch codex ` 后按 Tab 可选择 `save / switch / proxy / resume`。
`resume` 支持选项补全，`--cd` 支持目录补全。模型名与会话 ID 手动输入；补全过程不会启动 Codex 或读取聊天标题。

恢复功能通过 Codex 的本地 app-server 接口读取配置和会话，需要支持 `thread/list` 和 `config/read` 的 Codex 版本。
已用 Codex CLI 0.154.0 验证。选中后读取会话原目录下当前生效的配置，显式设置 provider 和模型，再执行 `codex resume <ID>`。
配置未指定模型时需要提供 `--model`。实际服务仍需支持该模型、认证和历史消息格式。

## 升级和卸载

重新运行 `./install.sh` 即升级。卸载：`./uninstall.sh`（保留账号配置、聊天记录和备份）。

## 配置范围

- `~/.config/ai-switch/`：本机保存的 Profiles 和配置备份。
- Codex：`CODEX_HOME`（默认 `~/.codex`）；Claude Code：`CLAUDE_CONFIG_DIR`（默认 `~/.claude`）；AGY：`~/.gemini`，凭据在 Keychain（service=gemini, account=antigravity）。

## 开发

```bash
go vet ./... && go test ./...
```
