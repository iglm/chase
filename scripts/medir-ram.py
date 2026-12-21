#!/usr/bin/env python3
"""Benchmark PSS reproducible de Chase (0.38, adopción RAM jcode).

Mide sobre el binario real, HOME fresco por réplica, sin
credenciales ni red salvo loopback, rutas deterministas 0 tokens:

  api-reposo        PSS en reposo del modo api
  api-tabla         tabla sintética N×8: pico y PSS post (1 s y 6 s)
  daemon            scheduler+api en UN proceso (chase daemon)
  dos-procesos      scheduler y api como procesos separados (suma PSS)

PSS sale de /proc/<pid>/smaps_rollup (Linux). Uso:

  go build -o /tmp/chase ./cmd/chase
  python3 scripts/medir-ram.py --bin /tmp/chase --replicas 3
  python3 scripts/medir-ram.py --bin /tmp/chase --gate   # compuerta CI

La compuerta (--gate) exige que tras la tabla el PSS post vuelva
cerca del reposo: post <= max(96 MiB, pico/3), en CADA réplica,
no solo en la mediana: una réplica pegada al pico es la
regresión aunque las demás vuelvan (así falló el CI en
3b331d7 con una sola réplica y así se escondía con mediana).
Es la regresión de la línea base 0.30 (pico 341 MiB, post
idéntico indefinidamente). Solo biblioteca estándar.
"""
import argparse, json, os, re, shutil, signal, socket, statistics
import subprocess, sys, tempfile, threading, time, urllib.request

def pss_kib(pid):
    try:
        with open(f"/proc/{pid}/smaps_rollup") as f:
            m = re.search(r"^Pss:\s+(\d+) kB", f.read(), re.M)
        return int(m.group(1)) if m else None
    except (FileNotFoundError, ProcessLookupError, PermissionError):
        return None

def sample_median(pid, k=5, gap=0.2):
    vals = []
    for _ in range(k):
        v = pss_kib(pid)
        if v:
            vals.append(v)
        time.sleep(gap)
    return int(statistics.median(vals)) if vals else None

class PeakSampler(threading.Thread):
    def __init__(self, pid, interval=0.005):
        super().__init__(daemon=True)
        self.pid, self.interval = pid, interval
        self.peak, self.stop_flag = 0, False
    def run(self):
        while not self.stop_flag:
            v = pss_kib(self.pid)
            if v:
                self.peak = max(self.peak, v)
            time.sleep(self.interval)
    def finish(self):
        self.stop_flag = True
        self.join(timeout=2)
        return self.peak

def free_port():
    s = socket.socket(); s.bind(("127.0.0.1", 0))
    p = s.getsockname()[1]; s.close(); return p

class Harness:
    def __init__(self, binary, rows):
        self.bin = os.path.abspath(binary)
        self.rows = rows
        self.root = tempfile.mkdtemp(prefix="chase-ram-")
        self.tabla_src = os.path.join(self.root, "tabla.csv")
        with open(self.tabla_src, "w") as f:
            f.write("c1,c2,c3,c4,c5,c6,c7,c8\n")
            for i in range(1, rows + 1):
                f.write(",".join(f"{((i*7+j*13) % 1000)/10:.1f}" for j in range(1, 9)) + "\n")

    def fresh(self, label, with_tabla=False):
        home = os.path.join(self.root, label, "home")
        cerebro = os.path.join(home, ".config", "Chase", "cerebro")
        os.makedirs(cerebro, exist_ok=True)
        tabla = None
        if with_tabla:
            tabla = os.path.join(cerebro, "tabla.csv")
            shutil.copyfile(self.tabla_src, tabla)
        return home, tabla

    def spawn(self, args, home, extra=None):
        env = {"HOME": home, "PATH": "/usr/bin:/bin", "LANG": "C.UTF-8",
               "CHASE_LANG": "es", "TERM": "dumb"}
        if extra:
            env.update(extra)
        return subprocess.Popen([self.bin] + args, env=env, cwd=self.root,
                                stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                stderr=subprocess.PIPE, text=True, bufsize=1)

    @staticmethod
    def kill(proc):
        if proc.poll() is None:
            proc.send_signal(signal.SIGTERM)
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill(); proc.wait(timeout=5)

    @staticmethod
    def wait_stdout(proc, needle, timeout=60):
        t0 = time.time()
        while time.time() - t0 < timeout:
            line = proc.stdout.readline()
            if not line:
                break
            if needle in line:
                return
        raise RuntimeError(f"timeout esperando {needle!r}")

    @staticmethod
    def http(port, path, payload=None, timeout=300):
        data = json.dumps(payload).encode() if payload is not None else None
        req = urllib.request.Request(f"http://127.0.0.1:{port}{path}", data=data,
                                     headers={"Content-Type": "application/json"})
        opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
        with opener.open(req, timeout=timeout) as r:
            return r.status, r.read().decode("utf-8", "replace")

    def api_tabla(self, i):
        home, tabla = self.fresh(f"api-tabla-{i}", with_tabla=True)
        port = free_port()
        proc = self.spawn(["api"], home, {"CHASE_API_ADDR": f"127.0.0.1:{port}"})
        try:
            self.wait_stdout(proc, "Chase API en")
            time.sleep(2.0)
            reposo = sample_median(proc.pid)
            sampler = PeakSampler(proc.pid); sampler.start()
            t0 = time.time()
            status, body = self.http(port, "/v1/chat/completions", {
                "model": "chase", "session": "ram",
                "messages": [{"role": "user", "content": f"analiza la tabla {tabla}"}]})
            wall = round(time.time() - t0, 2)
            pico = sampler.finish()
            time.sleep(1.0); post1 = sample_median(proc.pid)
            time.sleep(5.0); post6 = sample_median(proc.pid)
            txt = json.loads(body)["choices"][0]["message"]["content"]
            assert str(self.rows) in txt.replace(".", "").replace(",", "") or "filas" in txt, txt[:200]
            return {"reposo_kib": reposo, "pico_kib": pico, "post_1s_kib": post1,
                    "post_6s_kib": post6, "wall_s": wall, "status": status}
        finally:
            self.kill(proc)

    def daemon_vs_dos(self, i):
        # Un proceso: scheduler+api en el daemon.
        home, _ = self.fresh(f"daemon-{i}")
        port = free_port()
        proc = self.spawn(["daemon", "-daemon-channels", "scheduler,api"], home,
                          {"CHASE_API_ADDR": f"127.0.0.1:{port}"})
        try:
            self.wait_stdout(proc, "chase daemon:")
            time.sleep(2.0)
            daemon = sample_median(proc.pid)
            status, _ = self.http(port, "/v1/models")
            assert status == 200
        finally:
            self.kill(proc)
        # Dos procesos: api + scheduler separados, mismo trabajo.
        home2, _ = self.fresh(f"dos-{i}")
        port2 = free_port()
        api = self.spawn(["api"], home2, {"CHASE_API_ADDR": f"127.0.0.1:{port2}"})
        sched = None
        try:
            self.wait_stdout(api, "Chase API en")
            sched = self.spawn(["-scheduler"], home2)
            time.sleep(2.0)
            dos = (sample_median(api.pid) or 0) + (sample_median(sched.pid) or 0)
        finally:
            self.kill(api)
            if sched:
                self.kill(sched)
        return {"daemon_kib": daemon, "dos_procesos_kib": dos}

def median_rows(rows, key):
    vals = [r[key] for r in rows if r.get(key)]
    return int(statistics.median(vals)) if vals else None

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--bin", required=True)
    ap.add_argument("--replicas", type=int, default=3)
    ap.add_argument("--rows", type=int, default=200000)
    ap.add_argument("--gate", action="store_true", help="compuerta CI: post cerca del reposo")
    ap.add_argument("--json", default="", help="ruta para datos crudos JSON")
    args = ap.parse_args()
    if not os.path.exists("/proc/self/smaps_rollup"):
        print("medir-ram: PSS requiere Linux (/proc/*/smaps_rollup)", file=sys.stderr)
        return 2
    h = Harness(args.bin, args.rows)
    tabla, daemon = [], []
    for i in range(args.replicas):
        r = h.api_tabla(i); tabla.append(r); print(f"[api-tabla #{i}] {r}", flush=True)
        d = h.daemon_vs_dos(i); daemon.append(d); print(f"[daemon #{i}] {d}", flush=True)
    med = {k: median_rows(tabla, k) for k in ("reposo_kib", "pico_kib", "post_1s_kib", "post_6s_kib")}
    med.update({k: median_rows(daemon, k) for k in ("daemon_kib", "dos_procesos_kib")})
    print("\n| Escenario | PSS mediano |")
    print("|---|---|")
    for label, key in [("api reposo", "reposo_kib"), (f"api tabla {args.rows}×8 pico", "pico_kib"),
                       ("api tabla post 1 s", "post_1s_kib"), ("api tabla post 6 s", "post_6s_kib"),
                       ("daemon scheduler+api (1 proceso)", "daemon_kib"),
                       ("api+scheduler (2 procesos, suma)", "dos_procesos_kib")]:
        v = med[key]
        print(f"| {label} | {v} KiB ({v/1024:.1f} MiB) |" if v else f"| {label} | — |")
    if args.json:
        with open(args.json, "w") as f:
            json.dump({"tabla": tabla, "daemon": daemon, "medianas": med}, f, indent=2)
    if args.gate:
        # Cada réplica por su cuenta: la mediana no maquilla una
        # réplica pegada al pico.
        for i, r in enumerate(tabla):
            limite = max(96 * 1024, (r["pico_kib"] or 0) // 3)
            if not r["post_6s_kib"] or r["post_6s_kib"] > limite:
                print(f"COMPUERTA RAM: réplica {i} post 6s {r['post_6s_kib']} KiB > límite {limite} KiB "
                      f"(pico {r['pico_kib']} KiB): el heap no volvió cerca del reposo", file=sys.stderr)
                return 1
        print(f"COMPUERTA RAM OK: {len(tabla)}/{len(tabla)} réplicas volvieron "
              f"(post 6s mediano {med['post_6s_kib']} KiB, pico mediano {med['pico_kib']} KiB)")
    return 0

if __name__ == "__main__":
    sys.exit(main())
