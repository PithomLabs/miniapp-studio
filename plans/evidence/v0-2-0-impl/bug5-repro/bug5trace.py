import subprocess, socket, time, sys, threading, uuid

IMG="postgres@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71"
name=f"bug5-repro-{uuid.uuid4().hex[:8]}"
def run(*a, timeout=10):
    return subprocess.run(a, capture_output=True, text=True, timeout=timeout)
events=[]
lock=threading.Lock()
t0=time.time()
def log(kind, val):
    with lock: events.append((round(time.time()-t0,3), kind, val))
stop=False
def poll_socket():
    last=None
    while not stop:
        r=run("docker","exec",name,"pg_isready","-U","postgres","-d","postgres")
        v=r.stdout.strip()+r.stderr.strip()
        if v!=last: log("sock pg_isready", repr(v)); last=v
        time.sleep(0.05)
def poll_tcp_inside():
    last=None
    while not stop:
        r=run("docker","exec",name,"pg_isready","-h","127.0.0.1","-U","postgres","-d","postgres")
        v=r.stdout.strip()+r.stderr.strip()
        if v!=last: log("tcp-in pg_isready", repr(v)); last=v
        time.sleep(0.05)
def poll_host(port):
    last=None
    while not stop:
        try:
            s=socket.create_connection(("127.0.0.1",port),timeout=0.5)
            s.sendall(b"hello-startup-probe")
            try:
                data=s.recv(64)
                v=f"connected recv={data!r}"
            except ConnectionResetError as e:
                v=f"connected then RESET on recv: {e}"
            except Exception as e:
                v=f"connected then {type(e).__name__}: {e}"
            s.close()
        except ConnectionRefusedError as e:
            v=f"REFUSED {e.errno}"
        except ConnectionResetError as e:
            v=f"RESET on connect {e.errno}"
        except Exception as e:
            v=f"{type(e).__name__}: {e}"
        if v!=last: log("host tcp", v); last=v
        time.sleep(0.05)

try:
    r=run("docker","run","-d","--rm","--name",name,"-e","POSTGRES_PASSWORD=x","-e","POSTGRES_DB=postgres","-p","127.0.0.1::5432",IMG)
    print("run:",r.stdout.strip(),r.stderr.strip())
    for _ in range(50):
        r=run("docker","port",name,"5432")
        if r.stdout.strip(): break
        time.sleep(0.1)
    port=int(r.stdout.strip().rsplit(":",1)[1]); print("hostport",port,"name",name)
    ths=[threading.Thread(target=poll_socket,daemon=True),threading.Thread(target=poll_tcp_inside,daemon=True),threading.Thread(target=poll_host,args=(port,),daemon=True)]
    for t in ths: t.start()
    # wait until host connect succeeds with data or 25s
    deadline=time.time()+25
    ready=False
    while time.time()<deadline:
        r=run("docker","exec",name,"pg_isready","-h","127.0.0.1","-U","postgres")
        if r.returncode==0: ready=True; break
        time.sleep(0.1)
    print("tcp-in ready:",ready,"at",round(time.time()-t0,3))
    time.sleep(1.0)
    stop=True
    time.sleep(0.3)
    for ts,k,v in events: print(f"{ts:7.3f} {k:16s} {v}")
    print("--- container logs ---")
    print(run("docker","logs","--timestamps",name).stdout)
    print(run("docker","inspect","--format","restart={{.RestartCount}} status={{.State.Status}} started={{.State.StartedAt}} oom={{.State.OOMKilled}}",name).stdout)
finally:
    stop=True
    print(run("docker","rm","-fv",name).stdout)
    print("remaining check:", run("docker","ps","-a","--filter",f"name={name}").stdout)
