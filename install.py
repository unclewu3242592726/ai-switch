#!/usr/bin/env python3
"""User-local macOS installation; profiles and credentials are never packaged."""
import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import shlex
import shutil
import sys

ROOT = Path(__file__).resolve().parent
START = '# >>> ai-switch >>>'
END = '# <<< ai-switch <<<'
FILES = {
    'bin/ai-switch': 0o755,
    'lib/ai-switch/codex_resume.py': 0o644,
    'share/zsh/site-functions/_ai-switch': 0o644,
    'share/ai-switch/shell.zsh': 0o644,
}


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def strip_block(text):
    if START not in text and END not in text:
        return text
    if text.count(START) != 1 or text.count(END) != 1:
        raise ValueError('zshrc 中 ai-switch 标记不完整或重复，请先检查。')
    start = text.index(START)
    end = text.index(END) + len(END)
    if end < start:
        raise ValueError('zshrc 中 ai-switch 标记顺序错误。')
    if text[end:end + 1] == '\n':
        end += 1
    return text[:start] + text[end:]


def main():
    parser = argparse.ArgumentParser(description='安装或卸载 ai-switch（不迁移账号或聊天数据）')
    parser.add_argument('--prefix', type=Path, default=Path.home() / '.local')
    parser.add_argument('--no-shell', action='store_true', help='不修改 zshrc')
    parser.add_argument('--zshrc', type=Path, help='指定 zshrc 路径，默认使用 ZDOTDIR 或 ~/.zshrc')
    parser.add_argument('--uninstall', action='store_true')
    args = parser.parse_args()
    prefix = args.prefix.expanduser().resolve()
    manifest = prefix / 'share/ai-switch/install-manifest.json'
    previous = json.loads(manifest.read_text()) if manifest.exists() else {}
    zshrc = (args.zshrc or Path(os.environ.get('ZDOTDIR', str(Path.home()))) / '.zshrc').expanduser().absolute()
    if args.uninstall and previous.get('zshrc'):
        zshrc = Path(previous['zshrc'])
    text = zshrc.read_text() if zshrc.exists() else ''
    shell_enabled = not args.no_shell and (not args.uninstall or bool(previous.get('zshrc')))
    stripped = strip_block(text) if shell_enabled else text
    stamp = datetime.datetime.now().strftime('%Y%m%d-%H%M%S-%f')
    backup = prefix / 'share/ai-switch-backups' / stamp

    def save_backup(path, name):
        backup.mkdir(parents=True, exist_ok=True)
        dest = backup / name
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(path, dest)

    if args.uninstall:
        if not previous:
            raise ValueError('此目录没有 ai-switch 安装记录：' + str(prefix))
        # Only remove known package files that still match their installed hashes.
        for relative in FILES:
            path = prefix / relative
            if path.is_file() and not path.is_symlink() and digest(path) == previous.get('files', {}).get(relative):
                path.unlink()
            elif path.exists():
                print('保留已修改的文件：' + str(path))
        if shell_enabled and stripped != text:
            save_backup(zshrc, 'zshrc')
            zshrc.write_text(stripped)
        manifest.unlink()
        print('已卸载程序和补全；账号配置、聊天记录及安装备份已保留。')
        return

    for relative in FILES:
        if not (ROOT / relative).is_file():
            raise ValueError('安装包缺少文件：' + relative)
        target = prefix / relative
        if target.is_symlink() or (target.exists() and not target.is_file()):
            raise ValueError('安装目标不是普通文件，请使用其他 --prefix：' + str(target))
    installed = {}
    for relative, mode in FILES.items():
        source, target = ROOT / relative, prefix / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        if target.exists() and digest(target) != digest(source):
            save_backup(target, relative)
        temporary = target.with_name(target.name + '.install-' + str(os.getpid()))
        shutil.copyfile(source, temporary)
        temporary.chmod(mode)
        temporary.replace(target)
        installed[relative] = digest(target)
    if shell_enabled:
        hook = shlex.quote(str(prefix / 'share/ai-switch/shell.zsh'))
        updated = stripped.rstrip('\n') + '\n\n' + START + '\nsource ' + hook + '\n' + END + '\n'
        if updated != text:
            if zshrc.exists():
                save_backup(zshrc, 'zshrc')
            zshrc.parent.mkdir(parents=True, exist_ok=True)
            zshrc.write_text(updated)
    manifest.write_text(json.dumps({
        'version': '1.1.0', 'files': installed,
        'zshrc': str(zshrc) if shell_enabled else previous.get('zshrc'),
    }, indent=2) + '\n')
    print('已安装 ai-switch 1.1.0：' + str(prefix / 'bin/ai-switch'))
    if shell_enabled:
        print('重新打开终端，或运行：source ' + shlex.quote(str(zshrc)))
    else:
        print('手动启用 PATH 和补全：source ' + shlex.quote(str(prefix / 'share/ai-switch/shell.zsh')))
    if not shutil.which('gum'):
        print('交互菜单还需安装依赖：brew install gum')
    if backup.exists():
        print('旧文件备份：' + str(backup))


if __name__ == '__main__':
    try:
        main()
    except (OSError, ValueError) as error:
        print('错误：' + str(error), file=sys.stderr)
        sys.exit(1)
