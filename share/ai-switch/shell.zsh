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
