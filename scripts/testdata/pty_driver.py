#!/usr/bin/env python3
"""Interactive PTY driver for bootstrap tests: waits for each prompt,
then sends exactly one line — like a human, so read -s echo discipline
applies and no arrival-echo pollutes the transcript.

Usage: pty_driver.py SCRIPT PREFIX REPO STUDIO_BIN HOME TENANT
Reads nothing on stdin; prints the transcript on stdout, then PTY-DRIVER-RC.
"""
import os
import pty
import re
import select
import signal
import sys
import time

script, prefix, repo, studio, home, tenant = sys.argv[1:7]

argv = [script, "--prefix", prefix, "--allow-unprivileged-test",
        "--repo", repo, "--prebuilt", studio, "--tenant", tenant]
env = dict(os.environ, BOOTSTRAP_TEST_HOME=home)


def answer_for(prompt):
    m = re.search(r"([A-Z][A-Z0-9_]*)\s*(\([^)]*\)|\[[^\]]*\])?:\s*$", prompt)
    if m:
        if m.group(1) == empty_for:
            return ""
        return "SECRET-" + m.group(1)
    if "Type yes" in prompt:
        return "yes"
    if "Type install" in prompt:
        return "install"
    if "Type RESET" in prompt:
        return "RESET"
    return None


empty_for = os.environ.get("PTY_EMPTY_FOR", "")
prompt_log = os.environ.get("PTY_PROMPT_LOG", "")

pid, fd = pty.fork()
if pid == 0:
    os.execvpe("bash", ["bash", script] + argv[1:], env)

out = b""
answered = set()
start = time.time()
deadline = 240
rc = 1
try:
    while time.time() - start < deadline:
        r, _, _ = select.select([fd], [], [], 5)
        if r:
            try:
                chunk = os.read(fd, 65536)
            except OSError:
                break
            if not chunk:
                break
            out += chunk
        text = out.decode("utf-8", "replace")
        if text.endswith("\n"):
            continue  # last line complete; nothing awaiting input
        last = text.split("\n")[-1]
        if last in answered:
            continue
        ans = answer_for(last)
        if ans is None:
            continue
        if prompt_log:
            with open(prompt_log, "a") as f:
                f.write(last + "\n")
        # The same prompt text may legitimately repeat (retries)? No:
        # each bootstrap prompt appears once per run; key by full text.
        os.write(fd, (ans + "\n").encode())
        answered.add(last)
    try:
        wpid, status = os.waitpid(pid, os.WNOHANG)
        if wpid == 0:
            # Deadline hit with the child alive (unanswered prompt):
            # kill it so the test fails fast instead of hanging.
            out += b"\nPTY-DRIVER: deadline with child alive; killed\n"
            os.kill(pid, signal.SIGKILL)
            _, status = os.waitpid(pid, 0)
    except ChildProcessError:
        status = 0
    rc = os.waitstatus_to_exitcode(status)
finally:
    try:
        os.close(fd)
    except OSError:
        pass

sys.stdout.write(out.decode("utf-8", "replace"))
sys.stdout.write("\nPTY-DRIVER-RC=%d\n" % rc)
