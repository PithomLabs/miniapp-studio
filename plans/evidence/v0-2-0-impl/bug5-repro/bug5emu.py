import subprocess, socket, time, struct, uuid, sys
IMG="postgres@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71"
def run(*a,timeout=10): return subprocess.run(a,capture_output=True,text=True,timeout=timeout)
def startup_msg():
    body=struct.pack("!II",196608,0)+b"user\x00postgres\x00database\x00postgres\x00\x00"
    return struct.pack("!I",len(body)+4)+body
for trial in range(3):
    name=f"bug5-emu-{uuid.uuid4().hex[:8]}"
    r=run("docker","run","-d","--rm","--name",name,"-e","POSTGRES_PASSWORD=x","-e","POSTGRES_DB=postgres","-p","127.0.0.1::5432",IMG)
    port=None
    for _ in range(50):
        rr=run("docker","port",name,"5432")
        if rr.stdout.strip(): port=int(rr.stdout.strip().rsplit(":",1)[1]); break
        time.sleep(0.1)
    t0=time.time(); outcome=None; first_sock=None
    try:
        while time.time()-t0<30:
            rr=run("docker","exec",name,"pg_isready","-U","postgres","-d","postgres")
            if rr.returncode==0:
                first_sock=round(time.time()-t0,3)
                # harness: verifyLocalEndpoint immediately dials host TCP via pgx
                try:
                    s=socket.create_connection(("127.0.0.1",port),timeout=2)
                    s.sendall(startup_msg())
                    s.settimeout(2)
                    try: data=s.recv(64); outcome=f"recv={data[:20]!r} len={len(data)}"
                    except ConnectionResetError as e: outcome=f"RESET on read after startup sent: {e}"
                    except socket.timeout: outcome="timeout"
                    s.close()
                except Exception as e: outcome=f"{type(e).__name__}: {e}"
                break
            time.sleep(0.1)
        print(f"trial{trial} name={name} port={port} first_sock_ready_at={first_sock}s immediate_host_startup -> {outcome}")
        # then confirm real readiness eventually differs
        for _ in range(50):
            rr=run("docker","exec",name,"pg_isready","-h","127.0.0.1","-U","postgres")
            if rr.returncode==0: break
            time.sleep(0.2)
        print(f"  tcp-in ready at {round(time.time()-t0,3)}s restart={run('docker','inspect','--format','{{.RestartCount}}',name).stdout.strip()}")
    finally:
        run("docker","rm","-fv",name)
    print("  leftover:",run("docker","ps","-a","--filter",f"name={name}","--format","{{.Names}}").stdout.strip() or "(none)")
