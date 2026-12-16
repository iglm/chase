#!/usr/bin/env python3
"""Cara a cara historico de modelos (ruta medida entonces) sobre las 25 tareas multi-paso del benchmark
profesional Chase (2026-12-15). Reproducible: mismos prompts exactos de
../benchmark-profesional-2026-12-15/tareas-serias-matematicas.json, misma
instruccion de formato, temperatura 0, razonamiento bajo (forma Chase),
tope de salida amplio (1500) para no castigar razonadores.

La base y la clave se leen solo del entorno (CHASE_API_BASE y
CHASE_API_KEY) y nunca se imprimen ni se guardan. Sin base
configurada no corre: ninguna ruta viene recomendada por
defecto. Para corridas nuevas, Chase sugiere OpenRouter
(recomendado), APIs oficiales o runtimes locales; los IDs de
modelo de abajo son los del catalogo historico medido. Tope duro de gasto estimado: US$0.90 acumulado;
si se alcanza, se para y se reporta lo medido.
"""
import json, os, re, sys, time, urllib.request, urllib.error
from concurrent.futures import ThreadPoolExecutor

MODELS = ["glm-5.3-flash", "gpt-6.3-astra", "claude-opus-5-5", "kimi-k3.1-pro"]
SYSTEM = ("Responde en español. Muestra el procedimiento de forma breve y "
          "termina con los resultados finales claros, usando punto decimal.")
CAP_USD = 0.90
spent = 0.0

def api(key, path, payload=None):
    req = urllib.request.Request(
        os.environ["CHASE_API_BASE"].rstrip("/") + path,
        data=json.dumps(payload).encode() if payload else None,
        headers={"Authorization": "Bearer " + key,
                 "Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=180) as r:
        return json.load(r)

def numbers(text):
    # Numeros con punto/coma decimal, miles con punto, coma, espacio o
    # separador LaTeX (\,), y menos Unicode. Corregido tras verificacion
    # independiente 2026-12-15: el parser original castigaba formatos
    # legitimos (Claude 15/25 -> 24/25 al re-puntuar sin gastar API).
    text = (text or "").replace("\u2212", "-").replace("\\,", "")
    prev = None
    while prev != text:
        prev = text
        text = re.sub(r"(?<=\d)[ \u00a0](?=\d{3}\b)", "", text)
    out = []
    for tok in re.findall(r"-?\d[\d.,]*", text or ""):
        t = tok.strip(".,")
        try:
            if "," in t and "." in t:
                # 62.223.529,41 (miles con punto, decimal coma) o 62,223,529.41
                if t.rfind(",") > t.rfind("."):
                    t = t.replace(".", "").replace(",", ".")
                else:
                    t = t.replace(",", "")
            elif "," in t:
                parts = t.split(",")
                t = t.replace(",", ".") if len(parts[-1]) != 3 else t.replace(",", "")
            elif t.count(".") > 1:
                t = t.replace(".", "")
            out.append(float(t))
        except ValueError:
            pass
    return out

def score(task, text):
    nums = numbers(text)
    hits = []
    for esp in task["espera"]:
        want = float(esp)
        tol = max(abs(want) * 0.005, 0.011)
        hits.append(any(abs(n - want) <= tol for n in nums))
    return hits

def call(key, model, task, rates):
    global spent
    payload = {"model": model, "temperature": 0, "max_tokens": 1500,
               "reasoning_effort": "low",
               "messages": [{"role": "system", "content": SYSTEM},
                            {"role": "user", "content": task["prompt"]}]}
    attempts, last_err = 0, ""
    while attempts < 3:
        attempts += 1
        t0 = time.time()
        try:
            r = api(key, "/chat/completions", payload)
            dt = time.time() - t0
            ch = (r.get("choices") or [{}])[0]
            text = (ch.get("message") or {}).get("content") or ""
            u = r.get("usage") or {}
            pin = u.get("prompt_tokens") or 0
            pout = u.get("completion_tokens") or 0
            cached = ((u.get("prompt_tokens_details") or {}).get("cached_tokens")
                      or u.get("cached_tokens") or 0)
            rate = rates.get(model, {})
            price = rate.get("price_usd_per_mtok", 0.45)
            cprice = rate.get("cache_read_usd_per_mtok", price)
            cost = (max(pin - cached, 0) * price + cached * cprice
                    + pout * price) / 1e6
            spent += cost
            hits = score(task, text)
            # Duplicado: bloque de >=80 chars repetido literal.
            dup = len(text) >= 160 and text[:80] in text[80:]
            return {"modelo": model, "tarea": task["id"], "ok_http": True,
                    "intentos": attempts, "latencia_s": round(dt, 2),
                    "tokens_entrada": pin, "tokens_salida": pout,
                    "tokens_cache": cached, "costo_usd": round(cost, 8),
                    "finish_reason": ch.get("finish_reason") or "",
                    "vacia": not text.strip(), "duplicada": dup,
                    "aciertos_valores": sum(hits), "valores": len(hits),
                    "correcta": all(hits), "respuesta": text}
        except urllib.error.HTTPError as e:
            body = e.read().decode(errors="replace")[:300]
            last_err = f"HTTP {e.code} {body}"
            if e.code == 400 and "reasoning" in body and "reasoning_effort" in payload:
                payload.pop("reasoning_effort")
                continue
            if e.code in (429, 502, 503) and attempts < 3:
                time.sleep(5 * attempts)
                continue
            break
        except Exception as e:  # red/timeout
            last_err = f"{type(e).__name__} {e}"
            if attempts < 3:
                time.sleep(5 * attempts)
                continue
            break
    return {"modelo": model, "tarea": task["id"], "ok_http": False,
            "intentos": attempts, "error": last_err, "correcta": False,
            "vacia": True, "duplicada": False, "tokens_entrada": 0,
            "tokens_salida": 0, "tokens_cache": 0, "costo_usd": 0,
            "latencia_s": 0, "aciertos_valores": 0,
            "valores": len(task["espera"]), "finish_reason": "",
            "respuesta": ""}

def main():
    key = os.environ.get("CHASE_API_KEY")
    if not key or not os.environ.get("CHASE_API_BASE"):
        sys.exit("Falta CHASE_API_BASE/CHASE_API_KEY en el entorno")
    tasks_path = sys.argv[1]
    out_path = sys.argv[2]
    tasks = json.load(open(tasks_path))["tareas"]
    bal0 = api(key, "/balance")
    rates = bal0.get("model_rates") or {}
    jobs = [(m, t) for t in tasks for m in MODELS]
    results = []
    with ThreadPoolExecutor(max_workers=4) as ex:
        futs = [ex.submit(call, key, m, t, rates) for m, t in jobs]
        for f in futs:
            r = f.result()
            results.append(r)
            print(r["modelo"], r["tarea"], "OK" if r["correcta"] else "--",
                  r["tokens_entrada"], r["tokens_salida"],
                  f"${r['costo_usd']:.6f}", flush=True)
            if spent > CAP_USD:
                print("TOPE US$0.90 ALCANZADO, parando", flush=True)
                break
    bal1 = api(key, "/balance")
    out = {"fecha": "2026-12-15", "modelos": MODELS,
           "saldo_antes_usd": bal0.get("balance_usd"),
           "saldo_despues_usd": bal1.get("balance_usd"),
           "tarifas_usd_mtok": {m: rates.get(m) for m in MODELS},
           "costo_estimado_total_usd": round(spent, 8),
           "resultados": sorted(results, key=lambda r: (r["modelo"], r["tarea"]))}
    json.dump(out, open(out_path, "w"), ensure_ascii=False, indent=1)
    print("SALDO", bal0.get("balance_usd"), "->", bal1.get("balance_usd"),
          "costo_est", round(spent, 6), "n", len(results))

if __name__ == "__main__":
    main()
