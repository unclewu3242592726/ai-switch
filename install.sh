#!/usr/bin/env bash
# 从源码构建并安装 ai-switch（需要 Go 1.23+）。用法: ./install.sh [--prefix DIR] [--no-shell]
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PREFIX="$HOME/.local"; SHELL_HOOK=1; UNINSTALL=0
START='# >>> ai-switch >>>'; END='# <<< ai-switch <<<'
while [[ $# -gt 0 ]]; do
    case "$1" in
        --prefix) PREFIX="$2"; shift 2 ;;
        --no-shell) SHELL_HOOK=0; shift ;;
        --uninstall) UNINSTALL=1; shift ;;
        *) echo "未知参数: $1" >&2; exit 1 ;;
    esac
done
ZSHRC="${ZDOTDIR:-$HOME}/.zshrc"

strip_block() {
    [[ -f "$ZSHRC" ]] || return 0
    grep -qF "$START" "$ZSHRC" || return 0
    cp "$ZSHRC" "$ZSHRC.ai-switch-backup.$(date +%Y%m%d%H%M%S)"
    sed -i '' "/^$START\$/,/^$END\$/d" "$ZSHRC"
}

if [[ $UNINSTALL -eq 1 ]]; then
    rm -f "$PREFIX/bin/ai-switch" "$PREFIX/share/zsh/site-functions/_ai-switch" "$PREFIX/share/ai-switch/shell.zsh"
    [[ $SHELL_HOOK -eq 1 ]] && strip_block
    echo "已卸载程序和补全；账号配置、聊天记录保留。"
    exit 0
fi

command -v go >/dev/null || { echo "需要 Go: brew install go" >&2; exit 1; }
mkdir -p "$PREFIX/bin" "$PREFIX/share/zsh/site-functions" "$PREFIX/share/ai-switch"
(cd "$ROOT" && go build -trimpath -ldflags "-s -w" -o "$PREFIX/bin/ai-switch.new" .)
mv -f "$PREFIX/bin/ai-switch.new" "$PREFIX/bin/ai-switch"
install -m 644 "$ROOT/share/zsh/site-functions/_ai-switch" "$PREFIX/share/zsh/site-functions/_ai-switch"
install -m 644 "$ROOT/share/ai-switch/shell.zsh" "$PREFIX/share/ai-switch/shell.zsh"
if [[ $SHELL_HOOK -eq 1 ]] && ! grep -qF "$START" "$ZSHRC" 2>/dev/null; then
    [[ -f "$ZSHRC" ]] && cp "$ZSHRC" "$ZSHRC.ai-switch-backup.$(date +%Y%m%d%H%M%S)"
    printf '\n%s\nsource %q\n%s\n' "$START" "$PREFIX/share/ai-switch/shell.zsh" "$END" >> "$ZSHRC"
fi
echo "已安装: $PREFIX/bin/ai-switch ($("$PREFIX/bin/ai-switch" --version))"
