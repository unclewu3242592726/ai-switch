# Sourced from .zshrc. Resolve our prefix without hard-coded user paths.
typeset _ai_switch_prefix=${${(%):-%x}:A:h:h:h}
typeset -U path fpath
path=("$_ai_switch_prefix/bin" $path)
fpath=("$_ai_switch_prefix/share/zsh/site-functions" $fpath)
if (( ! $+functions[compdef] )); then
    autoload -Uz compinit
    compinit
fi
autoload -Uz _ai-switch
compdef _ai-switch ai-switch
unset _ai_switch_prefix

# agy 不读取 ~/.gemini/.env；Gemini API 模式下由 ai-switch 写出环境文件，这里在子 shell 中注入后运行 agy。
agy() {
    if [[ -f "$HOME/.config/ai-switch/gemini-active.env" ]]; then
        ( source "$HOME/.config/ai-switch/gemini-active.env"; command agy "$@" )
    else
        command agy "$@"
    fi
}

# Grok CLI 通过环境变量读取配置；启用中转配置后由 ai-switch 写出环境文件，这里注入后运行 grok。
grok() {
    if [[ -f "$HOME/.config/ai-switch/grok-active.env" ]]; then
        ( source "$HOME/.config/ai-switch/grok-active.env"; command grok "$@" )
    else
        command grok "$@"
    fi
}
