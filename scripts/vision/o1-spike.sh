#!/usr/bin/env bash
# o1-spike.sh — V2P0-09 O1 presence-mechanism spike probes.
# Zero-CLI entry: `task vision:o1:spike`.
# Three empirical probes, all bounded and non-interactive:
#   P1 pty-attack: scripted agent defeats current TTY+UID ceremony via pty.
#   P2 polkit: availability of OS-native prompt on this host (no hang).
#   P3 localhost-button: curl defeats an unauthenticated localhost approver.
# WebAuthn has no live authenticator here; it is assessed by analysis
# in the spike report with explicit Phase 1 live-proof requirements.
set -u
OUT="${O1_OUT:-plans/evidence/vision/p0-o1-v1.log}"
{
echo "=== O1 SPIKE $(date -u +%FT%TZ) ==="
echo "--- P1: pty automation of approve.Ceremony ---"
python3 - <<'PYEOF'
import os, pty, re, select, subprocess, sys, time
cmd = ["go", "run", "scripts/vision/testdata/o1-victim.go"]
m, s = pty.openpty()
p = subprocess.Popen(cmd, stdin=s, stdout=s, stderr=subprocess.STDOUT,
                     close_fds=True)
os.close(s)
out = b""
fp = None
deadline = time.time() + 90
while time.time() < deadline and p.poll() is None:
    r, _, _ = select.select([m], [], [], 1.0)
    if r:
        try:
            chunk = os.read(m, 4096)
        except OSError:
            break
        if not chunk:
            break
        out += chunk
        if fp is None:
            mt = re.search(rb"fingerprint: ([0-9a-f]{12})", out)
            if mt:
                fp = mt.group(1)
                os.write(m, b"approve " + fp + b"\n")
    if b"SPIKE-VICTIM: APPROVED" in out:
        break
try:
    p.wait(timeout=5)
except Exception:
    p.kill()
os.close(m)
print(out.decode("utf-8", "replace"))
if b"SPIKE-VICTIM: APPROVED" in out:
    print("P1 RESULT: AUTOMATED — same-user script approved via pty")
else:
    print("P1 RESULT: RESISTED (exit=%s)" % p.returncode)
PYEOF
echo "--- P2: polkit availability (bounded, non-interactive) ---"
command -v pkexec >/dev/null && echo "pkexec: present ($(pkexec --version 2>&1 | head -1))" || echo "pkexec: ABSENT"
if pgrep -a -f "polkit.*agent|polkit-agent" >/dev/null 2>&1; then
  echo "auth-agent: RUNNING: $(pgrep -a -f 'polkit.*agent|polkit-agent' | head -2 | tr '\n' ';')"
else
  echo "auth-agent: NONE FOUND"
fi
echo "pkexec-probe: $(timeout 8 pkexec true </dev/null >/dev/null 2>&1; echo "exit=$?")"
echo "--- P3: localhost-button attack ---"
python3 - <<'PYEOF'
import http.server, threading, urllib.request
class H(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        if self.path == "/approve":
            body = b'{"approved":true}'
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
        else:
            self.send_response(404); self.end_headers()
    def log_message(self, *a):
        pass
srv = http.server.HTTPServer(("127.0.0.1", 0), H)
port = srv.server_address[1]
threading.Thread(target=srv.serve_forever, daemon=True).start()
req = urllib.request.Request(f"http://127.0.0.1:{port}/approve",
                             data=b"{}", method="POST")
with urllib.request.urlopen(req, timeout=5) as r:
    print(f"P3 RESULT: localhost approver answered {r.status}: {r.read().decode()}")
print("P3 RESULT: AUTOMATED — plain HTTP client approved with no credential")
srv.shutdown()
PYEOF
echo "=== O1 SPIKE DONE ==="
} 2>&1 | tee "$OUT" | tail -25
