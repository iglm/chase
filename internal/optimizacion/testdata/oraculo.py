#!/usr/bin/env python3
"""Oráculo Python (solo stdlib) de paridad para el paquete optimizacion.

Genera fixtures.json con casos sintéticos deterministas y valores esperados
calculados por vías independientes del Go donde eso es posible:
fuerza bruta (asignación, TSP, mochila, vértices del LP, conteo de caminos
para Brandes), Bellman-Ford (Dijkstra/A*), Prim (Kruskal), sistema lineal
(PageRank) y réplica exacta del SplitMix64 (Monte Carlo). Holt-Winters y
anomalías se calculan con la fórmula declarada, que es su definición.

Uso: python3 oraculo.py   (reescribe fixtures.json junto a este archivo)
"""
import itertools
import json
import math
import os
import random
import statistics

rng = random.Random(20261220)


# --- 45 Holt-Winters (fórmula declarada) ------------------------------------
def holt_winters(y, period, horizon):
    def run(alpha, beta, gamma):
        level = sum(y[:period]) / period
        if period == 1:
            trend = y[1] - y[0]
        else:
            trend = (sum(y[period:2 * period]) / period - level) / period
        seasonal = [y[i] - level for i in range(period)] if period > 1 else [0.0]
        sse = 0.0
        for t in range(period, len(y)):
            s = seasonal[t % period]
            err = y[t] - (level + trend + s)
            sse += err * err
            new_level = alpha * (y[t] - s) + (1 - alpha) * (level + trend)
            new_trend = beta * (new_level - level) + (1 - beta) * trend
            if period > 1:
                seasonal[t % period] = gamma * (y[t] - new_level) + (1 - gamma) * s
            level, trend = new_level, new_trend
        fc = [level + h * trend + seasonal[(len(y) + h - 1) % period]
              for h in range(1, horizon + 1)]
        return sse, fc

    grid = [i * 0.05 for i in range(1, 20)]
    gammas = grid if period > 1 else [0.0]
    best = None
    for a in grid:
        for b in grid:
            for g in gammas:
                sse, fc = run(a, b, g)
                if best is None or sse < best[0] - 1e-12:
                    best = (sse, a, b, g, fc)
    sse, a, b, g, fc = best
    return a, b, g, sse, fc


hw_cases = []
for period, n in [(4, 24), (4, 20), (12, 36), (12, 48), (1, 18), (1, 30),
                  (4, 32), (6, 36), (6, 24), (12, 60), (3, 21), (4, 16)]:
    base, slope = rng.uniform(50, 200), rng.uniform(-0.5, 1.5)
    seas = [rng.uniform(-15, 15) for _ in range(period)]
    series = [base + slope * t + seas[t % period] + rng.gauss(0, 2)
              for t in range(n)]
    a, b, g, sse, fc = holt_winters(series, period, 6)
    hw_cases.append({"series": series, "period": period, "horizon": 6,
                     "alpha": a, "beta": b, "gamma": g, "sse": sse,
                     "forecast": fc})


# --- 47 Anomalías (mediana/MAD) ---------------------------------------------
def robust_indices(xs, threshold):
    med = statistics.median(xs)
    mad = statistics.median([abs(x - med) for x in xs])
    idx = []
    for i, x in enumerate(xs):
        if mad == 0:
            score = math.inf if x > med else (-math.inf if x < med else 0.0)
        else:
            score = 0.6745 * (x - med) / mad
        if abs(score) > threshold:
            idx.append(i)
    return idx, med, mad


anomaly_cases = []
for k in range(20):
    n = rng.randint(15, 40)
    series = [rng.gauss(100, 5) for _ in range(n)]
    for _ in range(rng.randint(0, 3)):
        series[rng.randrange(n)] += rng.choice([-1, 1]) * rng.uniform(30, 60)
    threshold = rng.choice([3.5, 3.0, 5.0])
    idx, med, mad = robust_indices(series, threshold)
    anomaly_cases.append({"series": series, "threshold": threshold,
                          "indices": idx, "median": med, "mad": mad})
# caso MAD == 0
series = [10.0] * 12 + [25.0, 10.0, 3.0]
idx, med, mad = robust_indices(series, 3.5)
anomaly_cases.append({"series": series, "threshold": 3.5, "indices": idx,
                      "median": med, "mad": mad})

seasonal_cases = []
for k in range(10):
    period = rng.choice([4, 12])
    n = period * rng.randint(3, 5)
    seas = [rng.uniform(-20, 20) for _ in range(period)]
    series = [100 + seas[t % period] + rng.gauss(0, 1.5) for t in range(n)]
    series[rng.randrange(n)] += rng.choice([-1, 1]) * 40
    phase_med = [statistics.median(series[p::period]) for p in range(period)]
    residuals = [x - phase_med[t % period] for t, x in enumerate(series)]
    idx, _, _ = robust_indices(residuals, 3.5)
    seasonal_cases.append({"series": series, "period": period,
                           "threshold": 3.5, "indices": idx})


# --- 48 LP por enumeración de vértices --------------------------------------
def solve_linear(mat, vec):
    n = len(vec)
    aug = [row[:] + [vec[i]] for i, row in enumerate(mat)]
    for col in range(n):
        piv = max(range(col, n), key=lambda r: abs(aug[r][col]))
        if abs(aug[piv][col]) < 1e-12:
            return None
        aug[col], aug[piv] = aug[piv], aug[col]
        for r in range(n):
            if r != col:
                f = aug[r][col] / aug[col][col]
                for c in range(col, n + 1):
                    aug[r][c] -= f * aug[col][c]
    return [aug[i][n] / aug[i][i] for i in range(n)]


def lp_brute(maximize, obj, a_mat, b_vec, senses):
    n = len(obj)
    equations = [(row[:], b_vec[i]) for i, row in enumerate(a_mat)]
    for j in range(n):
        e = [0.0] * n
        e[j] = 1.0
        equations.append((e, 0.0))
    best = None
    for combo in itertools.combinations(range(len(equations)), n):
        x = solve_linear([equations[i][0] for i in combo],
                         [equations[i][1] for i in combo])
        if x is None or any(v < -1e-9 for v in x):
            continue
        feasible = True
        for i, row in enumerate(a_mat):
            lhs = sum(row[j] * x[j] for j in range(n))
            if senses[i] == 0 and lhs > b_vec[i] + 1e-7:
                feasible = False
            if senses[i] == 1 and lhs < b_vec[i] - 1e-7:
                feasible = False
            if senses[i] == 2 and abs(lhs - b_vec[i]) > 1e-7:
                feasible = False
        if not feasible:
            continue
        val = sum(obj[j] * x[j] for j in range(n))
        if best is None or (val > best if maximize else val < best):
            best = val
    return best


lp_cases = []
for k in range(12):  # maximizar, <=, acotado (A, b, c positivos)
    n, m = rng.randint(2, 4), rng.randint(2, 5)
    a = [[rng.uniform(0.1, 5) for _ in range(n)] for _ in range(m)]
    b = [rng.uniform(5, 50) for _ in range(m)]
    c = [rng.uniform(0.1, 10) for _ in range(n)]
    lp_cases.append({"maximize": True, "objective": c, "a": a, "b": b,
                     "senses": [0] * m, "status": "optimal",
                     "value": lp_brute(True, c, a, b, [0] * m)})
for k in range(8):  # minimizar, >= (dieta/fertilización)
    n, m = rng.randint(2, 4), rng.randint(2, 4)
    a = [[rng.uniform(0.1, 5) for _ in range(n)] for _ in range(m)]
    b = [rng.uniform(5, 40) for _ in range(m)]
    c = [rng.uniform(0.1, 10) for _ in range(n)]
    lp_cases.append({"maximize": False, "objective": c, "a": a, "b": b,
                     "senses": [1] * m, "status": "optimal",
                     "value": lp_brute(False, c, a, b, [1] * m)})
for k in range(6):  # igualdades + cotas, punto factible construido
    n = 3
    a = [[rng.uniform(0.1, 3) for _ in range(n)] for _ in range(2)]
    x0 = [rng.uniform(1, 5) for _ in range(n)]
    b = [sum(row[j] * x0[j] for j in range(n)) for row in a]
    senses = [2, 2]
    for j in range(n):
        e = [0.0] * n
        e[j] = 1.0
        a.append(e)
        b.append(x0[j] + rng.uniform(1, 5))
        senses.append(0)
    c = [rng.uniform(-5, 10) for _ in range(n)]
    lp_cases.append({"maximize": True, "objective": c, "a": a, "b": b,
                     "senses": senses, "status": "optimal",
                     "value": lp_brute(True, c, a, b, senses)})
for k in range(4):  # infactibles
    lo, hi = rng.uniform(5, 10), rng.uniform(0, 3)
    lp_cases.append({"maximize": True, "objective": [1.0, 1.0],
                     "a": [[1.0, 0.0], [1.0, 0.0]], "b": [lo, hi],
                     "senses": [1, 0], "status": "infeasible", "value": 0.0})
for k in range(4):  # no acotados
    lp_cases.append({"maximize": True, "objective": [1.0, 0.0],
                     "a": [[1.0, -1.0]], "b": [rng.uniform(0, 5)],
                     "senses": [0], "status": "unbounded", "value": 0.0})


# --- 49 Asignación por fuerza bruta -----------------------------------------
assignment_cases = []
for k in range(30):
    rows, cols = rng.randint(1, 6), rng.randint(1, 6)
    cost = [[rng.uniform(-5, 50) for _ in range(cols)] for _ in range(rows)]
    if rows <= cols:
        best = min(sum(cost[i][p[i]] for i in range(rows))
                   for p in itertools.permutations(range(cols), rows))
    else:
        best = min(sum(cost[p[j]][j] for j in range(cols))
                   for p in itertools.permutations(range(rows), cols))
    assignment_cases.append({"cost": cost, "total": best})


# --- 50 TSP: óptimo por fuerza bruta ----------------------------------------
tsp_cases = []
for k in range(20):
    n = rng.randint(5, 8)
    pts = [(rng.uniform(0, 100), rng.uniform(0, 100)) for _ in range(n)]
    dist = [[math.hypot(pts[i][0] - pts[j][0], pts[i][1] - pts[j][1])
             for j in range(n)] for i in range(n)]
    best = min(
        sum(dist[t[i]][t[(i + 1) % n]] for i in range(n))
        for t in ([0] + list(p) for p in itertools.permutations(range(1, n))))
    tsp_cases.append({"dist": dist, "optimum": best})


# --- 51 Monte Carlo: réplica exacta del SplitMix64 ---------------------------
MASK = (1 << 64) - 1


class SplitMix64:
    def __init__(self, seed):
        self.state = seed & MASK
        self.spare = None

    def uint64(self):
        self.state = (self.state + 0x9E3779B97F4A7C15) & MASK
        z = self.state
        z = ((z ^ (z >> 30)) * 0xBF58476D1CE4E5B9) & MASK
        z = ((z ^ (z >> 27)) * 0x94D049BB133111EB) & MASK
        return z ^ (z >> 31)

    def float64(self):
        return (self.uint64() >> 11) * (1.0 / (1 << 53))

    def norm(self):
        if self.spare is not None:
            v, self.spare = self.spare, None
            return v
        u1 = 1 - self.float64()
        u2 = self.float64()
        radius = math.sqrt(-2 * math.log(u1))
        theta = 2 * math.pi * u2
        self.spare = radius * math.sin(theta)
        return radius * math.cos(theta)


def summarize(samples):
    s = sorted(samples)
    n = len(s)
    mean = sum(s) / n
    sd = math.sqrt(sum((x - mean) ** 2 for x in s) / (n - 1)) if n > 1 else 0.0

    def pct(q):
        pos = q * (n - 1)
        lo, hi = math.floor(pos), math.ceil(pos)
        return s[lo] if lo == hi else s[lo] + (pos - lo) * (s[hi] - s[lo])

    return {"mean": mean, "sd": sd, "min": s[0], "max": s[-1],
            "p5": pct(0.05), "p50": pct(0.5), "p95": pct(0.95)}


mc_cases = []
for kind, params in [("normal", [100.0, 15.0]), ("normal", [0.0, 1.0]),
                     ("triangular", [10.0, 25.0, 60.0]),
                     ("triangular", [800.0, 1200.0, 2000.0]),
                     ("lognormal", [4.0, 0.5]), ("lognormal", [0.0, 1.0]),
                     ("normal", [2500.0, 300.0]),
                     ("triangular", [0.0, 0.5, 1.0]),
                     ("lognormal", [7.0, 0.3]), ("normal", [-5.0, 2.0])]:
    n, seed = 5000, rng.randrange(1 << 62)
    r = SplitMix64(seed)
    if kind == "normal":
        samples = [params[0] + params[1] * r.norm() for _ in range(n)]
    elif kind == "lognormal":
        samples = [math.exp(params[0] + params[1] * r.norm()) for _ in range(n)]
    else:
        a, mode, b = params
        samples = []
        for _ in range(n):
            u = r.float64()
            c = (mode - a) / (b - a)
            samples.append(a + math.sqrt(u * (b - a) * (mode - a)) if u < c
                           else b - math.sqrt((1 - u) * (b - a) * (b - mode)))
    case = {"kind": kind, "n": n, "seed": seed, "params": params}
    case.update(summarize(samples))
    mc_cases.append(case)


# --- 52 Dijkstra/A* por Bellman-Ford -----------------------------------------
def bellman_ford(n, edges, source):
    dist = [math.inf] * n
    dist[source] = 0.0
    for _ in range(n - 1):
        changed = False
        for f, t, w in edges:
            if dist[f] + w < dist[t]:
                dist[t] = dist[f] + w
                changed = True
        if not changed:
            break
    return dist


dijkstra_cases = []
for k in range(30):
    n = rng.randint(5, 14)
    edges = []
    for i in range(n):  # anillo: garantiza alcanzabilidad
        edges.append([i, (i + 1) % n, rng.uniform(0.5, 10)])
    for _ in range(rng.randint(n, 3 * n)):
        f, t = rng.randrange(n), rng.randrange(n)
        if f != t:
            edges.append([f, t, rng.uniform(0.1, 20)])
    source, target = 0, n - 1
    dist = bellman_ford(n, edges, source)
    rev = [[t, f, w] for f, t, w in edges]
    to_target = bellman_ford(n, rev, target)
    heuristic = [0.5 * d if math.isfinite(d) else 0.0 for d in to_target]
    dijkstra_cases.append({"n": n, "edges": edges, "source": source,
                           "target": target, "heuristic": heuristic,
                           "dist": dist, "cost": dist[target]})


# --- 53 Brandes por conteo de caminos mínimos --------------------------------
def bfs_counts(adj, s):
    n = len(adj)
    dist = [-1] * n
    sigma = [0.0] * n
    dist[s], sigma[s] = 0, 1.0
    queue = [s]
    order = []
    while queue:
        v = queue.pop(0)
        order.append(v)
        for w in adj[v]:
            if dist[w] < 0:
                dist[w] = dist[v] + 1
                queue.append(w)
            if dist[w] == dist[v] + 1:
                sigma[w] += sigma[v]
    return dist, sigma


betweenness_cases = []
for k in range(20):
    n = rng.randint(5, 10)
    directed = k % 2 == 0
    normalized = k % 3 == 0
    edge_set = set()
    for _ in range(rng.randint(n, 2 * n)):
        u, v = rng.randrange(n), rng.randrange(n)
        if u != v:
            edge_set.add((u, v) if directed else (min(u, v), max(u, v)))
    edges = sorted(edge_set)
    adj = [[] for _ in range(n)]
    for u, v in edges:
        adj[u].append(v)
        if not directed:
            adj[v].append(u)
    dists = [bfs_counts(adj, s) for s in range(n)]
    cb = [0.0] * n
    pairs = [(s, t) for s in range(n) for t in range(n) if s != t]
    if not directed:
        pairs = [(s, t) for s, t in pairs if s < t]
    for s, t in pairs:
        d_st, sig_st = dists[s][0][t], dists[s][1][t]
        if d_st < 0:
            continue
        for v in range(n):
            if v in (s, t):
                continue
            d_sv, sig_sv = dists[s][0][v], dists[s][1][v]
            d_vt, sig_vt = dists[v][0][t], dists[v][1][t]
            if d_sv >= 0 and d_vt >= 0 and d_sv + d_vt == d_st:
                cb[v] += sig_sv * sig_vt / sig_st
    if normalized and n > 2:
        scale = (n - 1) * (n - 2) if directed else (n - 1) * (n - 2) / 2
        cb = [x / scale for x in cb]
    betweenness_cases.append({"n": n, "edges": [list(e) for e in edges],
                              "directed": directed, "normalized": normalized,
                              "values": cb})


# --- 54 PageRank por sistema lineal ------------------------------------------
pagerank_cases = []
for k in range(20):
    n = rng.randint(3, 10)
    edge_set = set()
    for _ in range(rng.randint(n, 3 * n)):
        edge_set.add((rng.randrange(n), rng.randrange(n)))  # bucles incluidos
    edges = sorted(edge_set)
    damping = rng.choice([0.85, 0.9, 0.5])
    out = [[] for _ in range(n)]
    for u, v in edges:
        out[u].append(v)
    # (I - d*M) pr = (1-d)/n, M columna-estocástica con colgantes uniformes
    mat = [[(1.0 if i == j else 0.0) for j in range(n)] for i in range(n)]
    for u in range(n):
        targets = out[u] if out[u] else list(range(n))
        for v in targets:
            mat[v][u] -= damping / len(targets)
    values = solve_linear(mat, [(1 - damping) / n] * n)
    pagerank_cases.append({"n": n, "edges": [list(e) for e in edges],
                           "damping": damping, "values": values})


# --- 56 MST por Prim (bosque) -------------------------------------------------
mst_cases = []
for k in range(25):
    n = rng.randint(2, 12)
    edges = []
    for u in range(n):
        for v in range(u + 1, n):
            if rng.random() < 0.4:
                edges.append([u, v, rng.uniform(0.1, 50)])
    adj = [[] for _ in range(n)]
    for u, v, w in edges:
        adj[u].append((v, w))
        adj[v].append((u, w))
    visited = [False] * n
    total, edge_count, components = 0.0, 0, 0
    for start in range(n):
        if visited[start]:
            continue
        components += 1
        visited[start] = True
        while True:
            best = None
            for u in range(n):
                if not visited[u]:
                    continue
                for v, w in adj[u]:
                    if not visited[v] and (best is None or w < best[1]):
                        best = (v, w)
            if best is None:
                break
            visited[best[0]] = True
            total += best[1]
            edge_count += 1
    mst_cases.append({"n": n, "edges": edges, "total": total,
                      "edgeCount": edge_count, "components": components})


# --- 60 Mochila por fuerza bruta ----------------------------------------------
knapsack_cases = []
for k in range(30):
    n = rng.randint(1, 16)
    values = [rng.uniform(-2, 50) for _ in range(n)]
    weights = [rng.randint(0, 20) for _ in range(n)]
    capacity = rng.randint(0, 60)
    best = 0.0
    for mask in range(1 << n):
        w = sum(weights[i] for i in range(n) if mask >> i & 1)
        if w <= capacity:
            best = max(best, sum(values[i] for i in range(n) if mask >> i & 1))
    knapsack_cases.append({"values": values, "weights": weights,
                           "capacity": capacity, "best": best})

fixtures = {
    "holtWinters": hw_cases,
    "anomalies": anomaly_cases,
    "seasonalAnomalies": seasonal_cases,
    "lp": lp_cases,
    "assignment": assignment_cases,
    "tsp": tsp_cases,
    "monteCarlo": mc_cases,
    "dijkstra": dijkstra_cases,
    "betweenness": betweenness_cases,
    "pageRank": pagerank_cases,
    "mst": mst_cases,
    "knapsack": knapsack_cases,
}
out = os.path.join(os.path.dirname(os.path.abspath(__file__)), "fixtures.json")
with open(out, "w", encoding="utf-8") as f:
    json.dump(fixtures, f)
counts = {k: len(v) for k, v in fixtures.items()}
print("fixtures:", counts, "total:", sum(counts.values()))
