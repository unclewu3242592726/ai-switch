#!/usr/bin/env python3
"""Build a portable source/install archive from an explicit file allowlist."""
import hashlib
from pathlib import Path
import tarfile

import re

root = Path(__file__).resolve().parent
# Read version from the script itself to keep it DRY
_ver_match = re.search(r'^AI_SWITCH_VERSION="([^"]+)"', (root / 'bin/ai-switch').read_text(), re.M)
version = _ver_match.group(1) if _ver_match else '0.0.0'
name = f'ai-switch-{version}'
files = [
    'README.md', 'install.sh', 'uninstall.sh', 'install.py', 'build.py',
    'bin/ai-switch', 'lib/ai-switch/codex_resume.py',
    'share/zsh/site-functions/_ai-switch', 'share/ai-switch/shell.zsh',
    'tests/test_codex_resume.py', 'tests/test_install.py',
]
out = root / 'dist'
out.mkdir(exist_ok=True)
archive = out / (name + '.tar.gz')
with tarfile.open(archive, 'w:gz') as package:
    for relative in files:
        package.add(root / relative, arcname=name + '/' + relative, recursive=False)
checksum = hashlib.sha256(archive.read_bytes()).hexdigest()
archive.with_suffix(archive.suffix + '.sha256').write_text(checksum + '  ' + archive.name + '\n')
print(archive)
