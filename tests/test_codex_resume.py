import contextlib
import importlib.util
import io
from pathlib import Path
import subprocess
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("resume", Path(__file__).resolve().parents[1] / "lib/ai-switch/codex_resume.py")
resume = importlib.util.module_from_spec(spec)
spec.loader.exec_module(resume)


class FakeServer:
    pages = []
    calls = []
    config = {}

    def __enter__(self):
        return self

    def __exit__(self, *args):
        pass

    def call(self, method, params):
        self.calls.append((method, params))
        if method == "thread/list":
            return self.pages.pop(0)
        return {"config": self.config}


class ResumeTests(unittest.TestCase):
    def setUp(self):
        FakeServer.calls = []
        FakeServer.config = {"model_provider": "openai", "model": "current-model"}
        self.thread = {"id": "session-1", "modelProvider": "proxy", "cwd": "/private/tmp",
                       "preview": "old conversation", "updatedAt": 1}
        FakeServer.pages = [{"data": [self.thread], "nextCursor": None}]

    def run_main(self, args, selection=None):
        output = io.StringIO()
        with patch.object(resume, "CodexServer", FakeServer), \
             patch.object(resume.shutil, "which", return_value="/fake/bin"), \
             patch.object(resume.sys, "argv", ["resume"] + args), \
             patch.object(resume.os, "execvp") as execute, \
             patch.object(resume.subprocess, "run", return_value=selection), \
             contextlib.redirect_stdout(output):
            resume.main()
        return output.getvalue(), execute

    def test_pagination_all_providers_all_projects(self):
        FakeServer.pages = [
            {"data": [self.thread], "nextCursor": "page2"},
            {"data": [{**self.thread, "id": "session-2", "modelProvider": "openai"}],
             "nextCursor": None}]
        rows = resume.list_threads(FakeServer())
        self.assertEqual(len(rows), 2)
        for _, params in FakeServer.calls:
            self.assertEqual(params["modelProviders"], [])
            self.assertNotIn("cwd", params)
            self.assertFalse(params["archived"])
        self.assertEqual(FakeServer.calls[1][1]["cursor"], "page2")

    def test_current_config_overrides_historical_provider(self):
        _, execute = self.run_main(["session-1"])
        command = execute.call_args[0][1]
        self.assertIn('model_provider="openai"', command)
        self.assertIn("current-model", command)
        self.assertNotIn("proxy", command)
        self.assertEqual(command[2], "session-1")

    def test_reverse_switch_and_custom_model(self):
        FakeServer.config = {"model_provider": "proxy", "model": "proxy-model"}
        _, execute = self.run_main(["session-1", "--model", "override-model"])
        command = execute.call_args[0][1]
        self.assertIn('model_provider="proxy"', command)
        self.assertIn("override-model", command)

    def test_dry_run_does_not_resume(self):
        output, execute = self.run_main(["session-1", "--dry-run"])
        execute.assert_not_called()
        self.assertIn("codex resume session-1", output)

    def test_cancel_does_not_resume_or_read_config(self):
        _, execute = self.run_main([], subprocess.CompletedProcess([], 130, ""))
        execute.assert_not_called()
        self.assertEqual([c[0] for c in FakeServer.calls], ["thread/list"])

    def test_list_does_not_resume(self):
        output, execute = self.run_main(["--list"])
        self.assertIn("proxy", output)
        execute.assert_not_called()

    def test_unknown_session(self):
        with self.assertRaisesRegex(RuntimeError, "未找到"):
            self.run_main(["missing"])

    def test_missing_model_fails_instead_of_reusing_old_model(self):
        with self.assertRaisesRegex(RuntimeError, "没有指定模型"):
            resume.resume_command(self.thread, {}, "/private/tmp")

    def test_terminal_control_characters_are_removed(self):
        result = resume.label({**self.thread, "preview": "one\n\x1b[31mtwo"})
        self.assertNotIn("\n", result)
        self.assertNotIn("\x1b", result)


if __name__ == "__main__":
    unittest.main()
