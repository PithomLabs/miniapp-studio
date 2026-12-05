#!/usr/bin/env python3
"""Deterministic echo-discipline probe for secret_prompt.
Forks a PTY running: source prompt.sh, read one secret, read one
plain line. Types the secret ONLY after the prompt bytes appear
(the observed flake shape), then asserts: secret never echoed,
value captured exactly, echo restored for the plain line.
Usage: prompt_probe.py LIBDIR; exits 0 on all-green, 1 otherwise.
"""
import os
import pty
import select
import sys
import time

lib = sys.argv[1]
script = (
    "source " + lib + "/prompt.sh; "
    "secret_prompt VALUE 'ENTER-SECRET: ' && "
    "echo \"GOT=$VALUE\"; "
    "read -r PLAIN; echo \"PLAIN=$PLAIN\""
)

pid, fd = pty.fork()
if pid == 0:
    os.execvpe("bash", ["bash", "-c", script], dict(os.environ))

out = b""
deadline = time.time() + 30
phase = "wait-prompt"
secret = b"TOPSECRET-12345\n"
plain = b"visible-line\n"


def drain():
    global out
    r, _, _ = select.select([fd], [], [], 5)
    if r:
        try:
            chunk = os.read(fd, 65536)
        except OSError:
            return False
        if not chunk:
            return False
        out += chunk
    return True


failures = []
while time.time() < deadline:
    if not drain():
        break
    text = out.decode("utf-8", "replace")
    if phase == "wait-prompt" and "ENTER-SECRET: " in text:
        os.write(fd, secret)
        phase = "wait-got"
    elif phase == "wait-got" and "GOT=" in text:
        os.write(fd, plain)
        phase = "wait-plain"
    elif phase == "wait-plain" and "PLAIN=" in text:
        break

try:
    _, status = os.waitpid(pid, 0)
except ChildProcessError:
    status = 0
text = out.decode("utf-8", "replace")
if os.WEXITSTATUS(status) != 0:
    failures.append("snippet exit %d" % os.WEXITSTATUS(status))
if "TOPSECRET-12345" in text.replace("GOT=TOPSECRET-12345", ""):
    failures.append("secret echoed in transcript")
if "GOT=TOPSECRET-12345" not in text:
    failures.append("value not captured exactly")
if "visible-line" not in text:
    failures.append("echo not restored for plain reads")
if failures:
    print("FAIL: " + "; ".join(failures))
    print("--- transcript ---")
    print(text)
    sys.exit(1)
print("probe green")
