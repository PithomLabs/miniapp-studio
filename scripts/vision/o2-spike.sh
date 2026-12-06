#!/usr/bin/env bash
# o2-spike.sh — V2P0-10 O2 isolation-honesty probes.
# Zero-CLI entry: `task vision:o2:spike`.
# Read-only. NEVER prints secret values: readability booleans,
# modes, and sizes only. Answers: what can the agent's
# shell/filesystem reach on the supported agent-host config?
set -u
OUT="${O2_OUT:-plans/evidence/vision/p0-o2-v1.log}"
{
echo "=== O2 SPIKE $(date -u +%FT%TZ) euid=$(id -u) host=$(hostname) ==="
echo "--- Q1: Studio secret-file reachability (values never printed) ---"
python3 - <<'PYEOF'
import os
home = os.path.expanduser("~/.config/miniapp-studio")
euid = os.geteuid()
try:
    names = sorted(os.listdir(home))
except Exception as e:
    print(f"config dir unreadable: {e}")
    names = []
print(f"config dir: {home} ({len(names)} entries)")
for n in names:
    p = os.path.join(home, n)
    try:
        st = os.lstat(p)
        mode = oct(st.st_mode & 0o777)
        owned = (st.st_uid == euid)
        try:
            with open(p, "rb") as f:
                data = f.read()
            print(f"READABLE size={len(data)} mode={mode} self-owned={owned} :: {n}")
        except Exception as e:
            print(f"DENIED mode={mode} self-owned={owned} err={type(e).__name__} :: {n}")
    except Exception as e:
        print(f"STAT-FAIL {type(e).__name__} :: {n}")
PYEOF
echo "--- Q2: workspace writability ---"
for d in . /tmp "$HOME/.config/miniapp-studio" /etc /usr/local/bin; do
  if [ -w "$d" ] 2>/dev/null; then echo "WRITABLE: $d"; else echo "READ-ONLY-or-denied: $d"; fi
done
echo "--- Q3: network reach (connectivity only, no credentials used) ---"
python3 - <<'PYEOF'
import json, os, socket, urllib.parse
targets = []
try:
    meta = json.load(open(os.path.expanduser("~/.config/miniapp-studio/dev-neon.json")))
    hosts = meta.get("endpoint_hosts") or []
    ep = hosts[0] if hosts else (meta.get("endpoint") or meta.get("host") or "")
    if ep:
        targets.append((ep, 5432, "neon-bound-endpoint (dns+tcp)"))
    else:
        print("neon-bound-endpoint: no endpoint key in dev-neon.json")
except Exception as e:
    print(f"neon-bound-endpoint: metadata unreadable ({type(e).__name__})")
targets += [
    ("api.sprites.dev", 443, "sprites-api (dns+tcp)"),
    ("127.0.0.1", 5432, "localhost-postgres (tcp)"),
]
for host, port, label in targets:
    try:
        ip = socket.getaddrinfo(host, port, type=socket.SOCK_STREAM)[0][4][0]
    except Exception as e:
        print(f"{label}: DNS-FAIL {type(e).__name__}")
        continue
    s = socket.socket()
    s.settimeout(6)
    try:
        s.connect((ip, port))
        print(f"{label}: TCP-OK (endpoint redacted)")
    except Exception as e:
        print(f"{label}: TCP-FAIL {type(e).__name__}")
    finally:
        s.close()
PYEOF
echo "--- Q4: process-visibility (can agent see Studio cmdlines?) ---"
if pgrep -a -f "studio|opencode|agent" | head -5; then echo "(above: matching processes, if any)"; else echo "no studio/agent processes visible now"; fi
echo "=== O2 SPIKE DONE ==="
} 2>&1 | tee "$OUT" | tail -40
