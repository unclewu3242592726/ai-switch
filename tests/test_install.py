import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]


class InstallTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix='ai-switch-test-')
        self.addCleanup(self.temp.cleanup)
        self.prefix = (Path(self.temp.name) / 'prefix with spaces').resolve()
        self.rc = Path(self.temp.name) / 'custom.zshrc'
        self.rc.write_text('# existing settings\nexport TEST_SETTING=yes\n')

    def install(self, *args):
        return subprocess.run([
            sys.executable, str(ROOT / 'install.py'), '--prefix', str(self.prefix),
            '--zshrc', str(self.rc), *args,
        ], check=True, text=True, capture_output=True)

    def test_install_upgrade_completion_uninstall(self):
        self.install()
        exe = self.prefix / 'bin/ai-switch'
        self.assertIn('1.1.0', subprocess.check_output([str(exe), '--version'], text=True))
        self.assertIn('--dry-run', subprocess.check_output([str(exe), 'codex', 'resume', '--help'], text=True))
        original = self.rc.read_text()
        self.install()
        self.assertEqual(original, self.rc.read_text())
        # Loading the hook registers the correct command and completion function.
        script = '''source "$1"
[[ "${commands[ai-switch]}" == "$2/bin/ai-switch" ]] || exit 1
[[ "${_comps[ai-switch]}" == _ai-switch ]] || exit 2
_describe() { local -a got; got=("${(@P)2}"); print -l -- "${got[@]}"; }
words=(ai-switch codex ""); CURRENT=3
_ai-switch
words=(ai-switch codex resume ""); CURRENT=4
_ai-switch
'''
        result = subprocess.check_output([
            'zsh', '-f', '-c', script, 'zsh', str(self.rc), str(self.prefix),
        ], text=True)
        self.assertIn('resume:', result)
        self.assertIn('--dry-run:', result)
        # An outside bin symlink must locate the installed helper correctly.
        link = Path(self.temp.name) / 'ai-switch-link'
        link.symlink_to(exe)
        subprocess.run([str(link), 'codex', 'resume', '--help'], check=True, capture_output=True)
        self.install('--uninstall')
        self.assertFalse(exe.exists())
        self.assertNotIn('# >>> ai-switch >>>', self.rc.read_text())
        self.assertIn('export TEST_SETTING=yes', self.rc.read_text())

    def test_upgrade_backs_up_previous_binary(self):
        self.install()
        exe = self.prefix / 'bin/ai-switch'
        exe.write_text('#!/bin/bash\necho old-local-version\n')
        self.install()
        copies = list((self.prefix / 'share/ai-switch-backups').glob('*/bin/ai-switch'))
        self.assertTrue(any('old-local-version' in p.read_text() for p in copies))

    def test_no_shell_and_preserve_modified_file(self):
        before = self.rc.read_text()
        self.install('--no-shell')
        self.assertEqual(before, self.rc.read_text())
        helper = self.prefix / 'lib/ai-switch/codex_resume.py'
        helper.write_text('# user edited\n')
        self.install('--uninstall')
        self.assertTrue(helper.exists())
        self.assertEqual(before, self.rc.read_text())

    def test_invalid_shell_markers_do_not_install(self):
        self.rc.write_text('# >>> ai-switch >>>\n')
        with self.assertRaises(subprocess.CalledProcessError):
            self.install()
        self.assertFalse((self.prefix / 'bin/ai-switch').exists())

    def test_status_with_empty_profile_directories(self):
        # Load only function definitions; isolate config variables, not HOME.
        source = (ROOT / 'bin/ai-switch').read_text().split('# CLI 快捷命令支持')[0]
        definitions = Path(self.temp.name) / 'functions.sh'
        definitions.write_text(source)
        empty = Path(self.temp.name) / 'empty-config'
        for name in ('agy-profiles', 'codex-profiles', 'claude-profiles'):
            (empty / name).mkdir(parents=True)
        code = '''source "$1"
CONFIG_DIR="$2"
AGY_ACCOUNTS="$2/missing"
AGY_SETTINGS="$2/missing"
CODEX_CONFIG="$2/missing"
CLAUDE_SETTINGS="$2/missing"
gum() { :; }
show_status
'''
        output = subprocess.check_output(['bash', '-c', code, 'bash', str(definitions), str(empty)], text=True)
        self.assertIn('AGY(0) | Codex(0) | Claude(0)', output)


if __name__ == '__main__':
    unittest.main()
