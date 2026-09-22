#!/usr/bin/env python3
"""Browse all providers through Codex's local API, then resume with today's config."""
import argparse
import datetime
import json
import os
from pathlib import Path
import selectors
import shlex
import shutil
import subprocess
import sys
import time


class CodexServer:
    def __enter__(self):
        self.proc = subprocess.Popen(
            ["codex", "app-server", "--stdio"], stdin=subprocess.PIPE,
            stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, bufsize=0,
        )
        self.selector = selectors.DefaultSelector()
        self.selector.register(self.proc.stdout, selectors.EVENT_READ)
        self.buffer = b""
        self.sequence = 0
        try:
            self.call("initialize", {"clientInfo": {
                "name": "ai_switch_resume", "version": "1.0.0"}})
            self.send({"method": "initialized"})
        except BaseException:
            self.__exit__(None, None, None)
            raise
        return self

    def send(self, message):
        self.proc.stdin.write((json.dumps(message) + "\n").encode())

    def call(self, method, params):
        self.sequence += 1
        request_id = self.sequence
        self.send({"id": request_id, "method": method, "params": params})
        deadline = time.monotonic() + 30
        while True:
            while b"\n" not in self.buffer:
                remaining = deadline - time.monotonic()
                if remaining <= 0 or not self.selector.select(remaining):
                    raise RuntimeError("Codex 本地接口响应超时：" + method)
                chunk = os.read(self.proc.stdout.fileno(), 65536)
                if not chunk:
                    raise RuntimeError("Codex 本地接口已退出，请运行 codex doctor 检查。")
                self.buffer += chunk
            line, self.buffer = self.buffer.split(b"\n", 1)
            message = json.loads(line)
            if message.get("id") != request_id or "method" in message:
                continue
            if "error" in message:
                raise RuntimeError("Codex 接口失败：" + method + "（" +
                                   str(message["error"].get("code", "unknown")) + "）")
            return message["result"]

    def __exit__(self, *args):
        self.selector.close()
        self.proc.stdin.close()
        try:
            self.proc.wait(timeout=3)
        except subprocess.TimeoutExpired:
            self.proc.terminate()
            try:
                self.proc.wait(timeout=3)
            except subprocess.TimeoutExpired:
                self.proc.kill()
                self.proc.wait()
        self.proc.stdout.close()


def list_threads(server):
    threads = {}
    cursor = None
    seen = set()
    while True:
        page = server.call("thread/list", {
            "modelProviders": [], "sourceKinds": ["cli", "vscode"],
            "archived": False, "limit": 100, "sortKey": "updated_at",
            "sortDirection": "desc", "cursor": cursor,
        })
        for thread in page["data"]:
            threads[thread["id"]] = thread
        cursor = page.get("nextCursor")
        if not cursor:
            return list(threads.values())
        if cursor in seen:
            raise RuntimeError("Codex 返回了重复分页游标，已停止读取。")
        seen.add(cursor)


def clean(value):
    return " ".join("".join(c if c.isprintable() else " " for c in str(value)).split())


def label(thread):
    stamp = datetime.datetime.fromtimestamp(thread.get("updatedAt", 0))
    title = thread.get("name") or thread.get("preview") or "（无标题）"
    return "{} | {} | {} | {} | {}".format(
        thread["id"], stamp.strftime("%m-%d %H:%M"),
        clean(thread.get("modelProvider", "unknown")),
        clean(thread.get("cwd", "")), clean(title)[:100],
    )


def resume_command(thread, config, cwd, model=None):
    provider = config.get("model_provider") or "openai"
    model = model or config.get("model")
    if not model:
        raise RuntimeError("当前配置没有指定模型，请加 --model <模型名> 后重试。")
    # JSON's ordinary string escapes are valid TOML; no shell is involved.
    command = ["codex", "resume", thread["id"], "-C", cwd,
               "-c", "model_provider=" + json.dumps(provider, ensure_ascii=False),
               "--model", model]
    for key in ("model_reasoning_effort", "service_tier"):
        if config.get(key) is not None:
            command.extend(["-c", key + "=" + json.dumps(config[key], ensure_ascii=False)])
    return command


def main():
    parser = argparse.ArgumentParser(description="跨 provider 查找 Codex 会话，使用当前配置恢复。")
    parser.add_argument("session_id", nargs="?", help="会话 ID；省略则打开搜索列表")
    parser.add_argument("--list", action="store_true", help="只列出未归档的 CLI/IDE 会话")
    parser.add_argument("--dry-run", action="store_true", help="仅显示恢复命令，不启动会话")
    parser.add_argument("--model", help="本次恢复使用的模型（默认读取当前配置）")
    parser.add_argument("-C", "--cd", help="工作目录（默认使用会话原目录）")
    args = parser.parse_args()
    if not shutil.which("codex"):
        raise RuntimeError("找不到 codex 命令。")
    with CodexServer() as server:
        threads = list_threads(server)
    if args.list:
        for thread in threads:
            print(label(thread))
        if not threads:
            print("没有可恢复的未归档 CLI/IDE 会话。")
        return 0
    if not threads:
        print("没有可恢复的未归档 CLI/IDE 会话。")
        return 0
    by_id = {thread["id"]: thread for thread in threads}
    session_id = args.session_id
    if session_id is None:
        if not shutil.which("gum"):
            raise RuntimeError("搜索列表需要 gum；也可直接提供会话 ID。")
        result = subprocess.run([
            "gum", "filter", "--no-fuzzy-sort", "--height", "15",
            "--header", "跨 Provider 恢复 · 全部项目 · 输入标题 / provider / 路径搜索",
            "--placeholder", "搜索会话（Esc 取消）",
        ], input="\n".join(label(t) for t in threads) + "\n",
            stdout=subprocess.PIPE, text=True)
        if result.returncode or not result.stdout.strip():
            return 0
        session_id = result.stdout.split(" | ", 1)[0].strip()
    if session_id not in by_id:
        raise RuntimeError("未找到该会话 ID；请用 --list 查看未归档的 CLI/IDE 会话。")
    thread = by_id[session_id]
    cwd = str(Path(args.cd or thread.get("cwd") or os.getcwd()).expanduser().resolve())
    if not Path(cwd).is_dir():
        raise RuntimeError("会话目录不存在，请用 --cd 指定新目录：" + clean(cwd))
    # Re-read after the picker closes so a concurrent profile change is respected.
    with CodexServer() as server:
        config = server.call("config/read", {"cwd": cwd, "includeLayers": False})["config"]
    command = resume_command(thread, config, cwd, args.model)
    print("恢复会话：" + session_id)
    print("原 Provider：{} → 当前 Provider：{}；模型：{}".format(
        clean(thread.get("modelProvider", "unknown")),
        clean(config.get("model_provider") or "openai"), clean(args.model or config.get("model"))))
    print("工作目录：" + clean(cwd))
    if args.dry_run:
        print(shlex.join(command))
        return 0
    sys.stdout.flush()
    os.execvp(command[0], command)


if __name__ == "__main__":
    try:
        sys.exit(main())
    except KeyboardInterrupt:
        sys.exit(130)
    except (OSError, ValueError, RuntimeError) as exc:
        print("错误：" + clean(exc), file=sys.stderr)
        sys.exit(1)
