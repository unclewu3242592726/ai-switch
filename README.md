# ai-switch

在 macOS 上切换 Gemini / AGY、Codex 和 Claude Code 配置，并跨 provider 恢复 Codex 会话。

## 在另一台 Mac 安装

需要 macOS、Bash、Python 3.9+。交互菜单使用 `gum`；相应 AI CLI 需自行安装和登录。
默认终端 zsh 支持自动补全。Intel 和 Apple Silicon 使用同一份脚本包；目前仅在本机 macOS 上验证。

如果已经安装 Homebrew：

```bash
brew install gum python
```

将 `ai-switch-1.1.0.tar.gz` 和对应的 `.sha256` 文件复制到另一台 Mac，在同一个目录运行：

```bash
shasum -a 256 -c ai-switch-1.1.0.tar.gz.sha256
tar -xzf ai-switch-1.1.0.tar.gz
cd ai-switch-1.1.0
./install.sh
source "${ZDOTDIR:-$HOME}/.zshrc"
ai-switch --version
```

安装默认写入 `~/.local/bin`、`~/.local/lib/ai-switch`、`~/.local/share`。
安装器在 `.zshrc`（遵循 `ZDOTDIR`）加入一个有明确起止标记的加载块，自动设置 PATH 和补全。
已有 shell 配置会备份。也可用 `./install.sh --no-shell` 自行管理 shell，或用 `--prefix /目标目录` 自定义安装位置。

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

解压新版本后再运行 `./install.sh` 即可升级；不需要先卸载。
被覆盖的程序和 shell 配置会备份到 `~/.local/share/ai-switch-backups/`。

在解压后的安装包目录运行：

```bash
./uninstall.sh
# 自定义安装位置时：
./uninstall.sh --prefix /原安装目录
```

卸载只移除安装记录中未被修改的程序文件，以及 `.zshrc` 的 ai-switch 加载块；保留账号配置、聊天记录和备份。
卸载后重新打开终端使 PATH 和补全状态刷新。

## 配置和分发范围

- `~/.config/ai-switch/`：本机保存的 Profiles 和配置备份。
- Codex：使用 `CODEX_HOME`，未设置时使用 `~/.codex`。
- Claude Code：使用 `CLAUDE_CONFIG_DIR`，未设置时使用 `~/.claude`。
- AGY：使用 `~/.gemini`。

安装包不包含账号信息、API Key、已保存 Profiles 或聊天记录。安装程序不会自动同步不同 Mac 的对话。
`codex resume` 的统一列表仅覆盖当前 Mac、当前 `CODEX_HOME` 中的未归档 CLI/IDE 会话。

## 从源码制作安装包

```bash
python3 -m unittest discover -s tests
python3 build.py
```

产物位于 `dist/`，可以通过 AirDrop、文件共享或 Git 仓库分发。本项目未发布到公开仓库或 Homebrew tap。
构建脚本采用文件白名单，不会将用户配置目录、安装备份和聊天数据放进压缩包。
