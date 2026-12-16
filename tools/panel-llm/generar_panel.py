#!/usr/bin/env python3
"""Panel mensual de LLM para Chase.

Lee el catalogo vivo entero de OpenRouter (o una foto con --catalogo) y
genera docs/panel-llm-mensual.md y docs/panel-llm-mensual.en.md: de cada
modelo, que hace (modalidades, herramientas, razonamiento), para que sirve
en Chase (regla por clase y especialidad), contexto y precio. Sin claves:
el catalogo es publico. Solo biblioteca estandar.

Uso: python3 tools/panel-llm/generar_panel.py [--catalogo foto.json]
Lo corre cada mes .github/workflows/panel-llm-mensual.yml.
"""
import argparse, json, sys, urllib.request
from collections import Counter
from datetime import date
from pathlib import Path

URL = "https://openrouter.ai/api/v1/models?output_modalities=all"

CLASES = [  # salida principal -> (es, en, uso_es, uso_en)
    ("decisions", "Decisiones", "Decisions",
     "clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar",
     "classify and decide routes without writing: routing, tagging, approve/reject"),
    ("embeddings", "Embeddings", "Embeddings",
     "memoria semantica: convertir textos en vectores para buscar por significado",
     "semantic memory: turn text into vectors to search by meaning"),
    ("rerank", "Rerank", "Rerank",
     "reordenar candidatos de busqueda para quedarse con los mejores",
     "reorder search candidates to keep the best ones"),
    ("transcription", "Transcripcion", "Transcription",
     "pasar audio a texto: notas de voz, reuniones, videos",
     "turn audio into text: voice notes, meetings, videos"),
    ("speech", "Voz", "Speech",
     "leer en voz alta: respuestas habladas, podcasts, accesibilidad",
     "read aloud: spoken replies, podcasts, accessibility"),
    ("image", "Imagen", "Image",
     "crear o editar imagenes: portadas, ilustraciones, quitar fondo",
     "create or edit images: covers, illustrations, background removal"),
    ("video", "Video", "Video",
     "crear video desde texto o imagen: clips y tutoriales",
     "create video from text or image: clips and tutorials"),
    ("audio", "Audio", "Audio",
     "conversar por audio de entrada y salida",
     "converse with audio in and out"),
    ("text", "Texto", "Text",
     "chat, redaccion, codigo, analisis: el trabajo general del modelo principal",
     "chat, writing, code, analysis: the main model's general work"),
]
ESPECIAL = [  # palabra en el id -> (uso_es, uso_en)
    ("summar", "resumir documentos largos barato", "summarize long documents cheaply"),
    ("extract", "extraer datos estructurados de documentos", "extract structured data from documents"),
    ("classify", "clasificar textos y documentos", "classify texts and documents"),
    ("sonar", "investigar en la web con citas", "research the web with citations"),
    ("search", "buscar en la web con citas", "search the web with citations"),
    ("coder", "programar: generar y corregir codigo", "coding: generate and fix code"),
    ("code", "programar: generar y corregir codigo", "coding: generate and fix code"),
    ("translate", "traducir entre idiomas", "translate between languages"),
    ("guard", "guardarrail: detectar contenido riesgoso", "guardrail: detect risky content"),
    ("safeguard", "guardarrail: detectar contenido riesgoso", "guardrail: detect risky content"),
    ("ocr", "leer texto de imagenes y documentos escaneados", "read text from images and scanned documents"),
    ("router", "router: elige solo el modelo segun la pregunta", "router: picks the model itself per question"),
    ("fusion", "varios modelos responden y uno sintetiza: preguntas caras", "several models answer and one synthesizes: expensive questions"),
]

def clase(m):
    salidas = m["architecture"]["output_modalities"]
    for clave, *_ in CLASES:
        if clave in salidas:
            return clave
    return "text"

def precio(m, campo):
    try:
        return float(m["pricing"].get(campo) or 0) * 1_000_000
    except (TypeError, ValueError):
        return 0.0

def fmt_precio(v):
    if v < 0:
        return "abierto"
    if v == 0:
        return "0"
    return f"{v:.4g}"

def que_hace(m, lang):
    a = m["architecture"]
    entra = "+".join(a["input_modalities"])
    sale = "+".join(a["output_modalities"])
    extras = []
    params = m.get("supported_parameters") or []
    if "tools" in params:
        extras.append("herramientas" if lang == "es" else "tools")
    if "reasoning" in params or m.get("reasoning"):
        extras.append("razonamiento" if lang == "es" else "reasoning")
    if "web_search" in (m.get("pricing") or {}):
        extras.append("busqueda web" if lang == "es" else "web search")
    return f"{entra} -> {sale}" + (f" ({', '.join(extras)})" if extras else "")

def para_que(m, lang):
    mid = m["id"].lower().split(":")[0]  # :free/:batch son variantes, no especialidad
    if mid.startswith("openrouter/"):
        return ("router de OpenRouter: elige solo el modelo segun la pregunta"
                if lang == "es" else
                "OpenRouter router: picks the model itself per question")
    for palabra, uso_es, uso_en in ESPECIAL:
        if palabra in mid:
            return uso_es if lang == "es" else uso_en
    c = clase(m)
    for clave, _, _, uso_es, uso_en in CLASES:
        if clave == c:
            base = uso_es if lang == "es" else uso_en
            break
    entra = m["architecture"]["input_modalities"]
    if c == "text" and "image" in entra:
        base += "; ve imagenes (fotos, capturas, hojas enfermas)" if lang == "es" else "; sees images (photos, screenshots)"
    if c == "text" and "file" in entra:
        base += "; lee archivos" if lang == "es" else "; reads files"
    return base

def notas(m, lang):
    n = []
    if m["id"].endswith(":free"):
        n.append("gratis" if lang == "es" else "free")
    if m["id"].endswith(":batch"):
        n.append("batch mitad de precio" if lang == "es" else "batch half price")
    if m["id"].startswith("~"):
        n.append("alias movil" if lang == "es" else "moving alias")
    if m.get("is_open_weight") or m.get("hugging_face_id"):
        n.append("pesos abiertos, descargable" if lang == "es" else "open weights, downloadable")
    if m.get("expiration_date"):
        n.append(("vence " if lang == "es" else "expires ") + str(m["expiration_date"])[:10])
    return ", ".join(n) or "-"

def esc(s):
    return str(s).replace("|", "\\|")

def panel(modelos, lang, hoy):
    es = lang == "es"
    por_clase = Counter(clase(m) for m in modelos)
    gratis = [m for m in modelos if m["id"].endswith(":free")]
    batch = [m for m in modelos if m["id"].endswith(":batch")]
    abiertos = [m for m in modelos if m.get("is_open_weight") or m.get("hugging_face_id")]
    L = []
    L.append("# Panel mensual de LLM — que hace cada modelo y para que sirve" if es
             else "# Monthly LLM panel — what each model does and what it is for")
    L.append("")
    L.append(f"{'Actualizado' if es else 'Updated'}: {hoy} · "
             f"{'Fuente' if es else 'Source'}: `{URL}` · "
             f"{len(modelos)} {'modelos' if es else 'models'}")
    L.append("")
    L.append(("Este panel se regenera solo cada mes (GitHub Actions, dia 1) para "
              "decidir con datos que modelo usa Chase en cada trabajo. Precios en "
              "US$ por 1M de tokens entrada/salida; cambian, Chase los lee en vivo "
              "antes de gastar. Estar en el catalogo no prueba calidad en espanol: "
              "eso se prueba modelo por modelo antes de adoptarlo."
              if es else
              "This panel regenerates itself every month (GitHub Actions, day 1) to "
              "decide with data which model Chase uses for each job. Prices in US$ "
              "per 1M input/output tokens; they change, Chase reads them live before "
              "spending. Being in the catalog does not prove quality: that is tested "
              "model by model before adopting."))
    L.append("")
    L.append("## " + ("Como decidir" if es else "How to decide"))
    L.append("")
    filas = [
        ("Trabajo diario", "Daily work", "router `openrouter/auto` o texto barato con herramientas",
         "`openrouter/auto` router or cheap text with tools"),
        ("Codigo fuerte", "Strong code", "routers de codigo (`auto-code`, `pareto-code`) o especialista coder",
         "code routers (`auto-code`, `pareto-code`) or a coder specialist"),
        ("Sin plata (saldo 0)", "No money (zero balance)", "variantes `:free` de cada clase, declarado, nunca defecto silencioso",
         "`:free` variants of each class, declared, never a silent default"),
        ("Sin afan", "No hurry", "variantes `:batch`, mitad de precio: resumir libros, indexar, traducir",
         "`:batch` variants, half price: summarize books, index, translate"),
        ("Resumir/extraer/clasificar", "Summarize/extract/classify", "especialistas de decisiones o summarize/extract baratos",
         "cheap decision or summarize/extract specialists"),
        ("Investigar con citas", "Research with citations", "modelos con busqueda web (Sonar y similares)",
         "models with web search (Sonar and similar)"),
        ("Memoria y busqueda", "Memory and search", "embeddings + rerank, ojala gratis o locales",
         "embeddings + rerank, ideally free or local"),
        ("Sin internet", "Offline", "pesos abiertos descargables al motor propio de Chase, segun RAM y licencia",
         "open weights downloadable to Chase's own engine, per RAM and license"),
    ]
    L.append(f"| {'Trabajo' if es else 'Job'} | {'Que buscar en este panel' if es else 'What to look for here'} |")
    L.append("|---|---|")
    for trabajo_es, trabajo_en, buscar_es, buscar_en in filas:
        L.append(f"| {trabajo_es if es else trabajo_en} | {buscar_es if es else buscar_en} |")
    L.append("")
    L.append("## " + ("Resumen del mes" if es else "Monthly summary"))
    L.append("")
    L.append(f"- {'Gratis' if es else 'Free'} (`:free`): {len(gratis)} · "
             f"Batch (`:batch`): {len(batch)} · "
             f"{'Pesos abiertos' if es else 'Open weights'}: {len(abiertos)}")
    for clave, nombre_es, nombre_en, _, _ in CLASES:
        if por_clase.get(clave):
            L.append(f"- {nombre_es if es else nombre_en}: {por_clase[clave]}")
    L.append("")
    # Catalogo local: lo que corre en el equipo con el motor propio de Chase,
    # sin Ollama ni API. Probados = medidos en Chase; candidatos = pesos
    # abiertos del catalogo vivo, licencia y tamano por verificar al adoptar.
    L.append("## " + ("Catalogo local (sin internet, motor propio de Chase)" if es
                      else "Local catalog (offline, Chase's own engine)"))
    L.append("")
    L.append(("Chase descarga el modelo y su propio motor verificado; no depende de "
              "Ollama ni de ningun programa externo. `chase modelo-local` mira la RAM "
              "y recomienda. Probados en espanol en Chase:"
              if es else
              "Chase downloads the model and its own verified engine; it does not depend "
              "on Ollama or any external program. `chase modelo-local` checks RAM and "
              "recommends. Tested in Spanish in Chase:"))
    L.append("")
    L.append(f"| {'Modelo local' if es else 'Local model'} | {'Equipo' if es else 'Machine'} | "
             f"{'Descarga' if es else 'Download'} | RAM | {'Espanol probado' if es else 'Spanish tested'} | "
             f"{'Licencia' if es else 'License'} |")
    L.append("|---|---|---|---|---|---|")
    probados = [
        ("Qwen2.5 0.5B Q4_K_M", "2 GB", "491 MB", "646 MB", "4/5", "Apache-2.0"),
        ("Qwen2.5 1.5B Q4_K_M", "4 GB+", "1117 MB", "1888 MB", "4/5", "Apache-2.0"),
        ("SmolLM2 360M Q8_0", "2 GB", "386 MB", "570 MB", "3/5",
         "verificar al adoptar" if es else "verify before adopting"),
        ("SmolLM2 1.7B", "4 GB+", "1056 MB", "2824 MB", "3/5",
         "verificar al adoptar" if es else "verify before adopting"),
        ("Llama 3.2 1B", "4 GB+", "808 MB", "1508 MB",
         "1/5, no recomendado en espanol" if es else "1/5, not recommended in Spanish",
         "verificar al adoptar" if es else "verify before adopting"),
    ]
    for fila in probados:
        L.append("| " + " | ".join(fila) + " |")
    L.append("")
    L.append(("Auxiliares locales: con el modelo local y el motor propio corren tambien "
              "texto, decisiones y embeddings en el equipo; rerank es BM25 local mas "
              "reorden del auxiliar de decisiones. Vision no se finge con un modelo "
              "solo-texto. Menos de 2 GB de RAM: API o herramientas deterministas."
              if es else
              "Local auxiliaries: with the local model and own engine, text, decisions "
              "and embeddings also run on the machine; rerank is local BM25 plus "
              "decision-auxiliary reordering. Vision is not faked with a text-only "
              "model. Under 2 GB RAM: API or deterministic tools."))
    L.append("")
    abiertos_clase = Counter(clase(m) for m in abiertos)
    L.append((f"Candidatos descargables del catalogo vivo: {len(abiertos)} modelos de "
              "pesos abiertos (nota «pesos abiertos, descargable» en las tablas de "
              "abajo), por clase: " if es else
              f"Downloadable candidates from the live catalog: {len(abiertos)} open-weight "
              "models (\"open weights, downloadable\" note in the tables below), by class: ")
             + ", ".join(f"{(n_es if es else n_en)} {abiertos_clase[c]}"
                         for c, n_es, n_en, _, _ in CLASES if abiertos_clase.get(c))
             + (". Antes de adoptar uno: verificar licencia comercial, tamano GGUF "
                "segun RAM y espanol real; el panel mensual marca los nuevos."
                if es else
                ". Before adopting one: verify commercial license, GGUF size per RAM "
                "and real Spanish; the monthly panel flags new ones."))
    L.append("")
    for clave, nombre_es, nombre_en, uso_es, uso_en in CLASES:
        grupo = sorted([m for m in modelos if clase(m) == clave],
                       key=lambda m: (precio(m, "prompt"), m["id"]))
        if not grupo:
            continue
        L.append(f"## {nombre_es if es else nombre_en} ({len(grupo)})")
        L.append("")
        L.append(uso_es if es else uso_en)
        L.append("")
        L.append(f"| {'Modelo' if es else 'Model'} | {'Que hace' if es else 'What it does'} | "
                 f"{'Para que sirve en Chase' if es else 'What it is for in Chase'} | "
                 f"{'Contexto' if es else 'Context'} | US$/1M in/out | {'Notas' if es else 'Notes'} |")
        L.append("|---|---|---|---|---|---|")
        for m in grupo:
            ctx = m.get("context_length") or 0
            ctx_txt = f"{ctx // 1000}k" if ctx >= 1000 else str(ctx or "-")
            L.append(f"| `{esc(m['id'])}` | {esc(que_hace(m, lang))} | {esc(para_que(m, lang))} | "
                     f"{ctx_txt} | {fmt_precio(precio(m, 'prompt'))}/{fmt_precio(precio(m, 'completion'))} | "
                     f"{esc(notas(m, lang))} |")
        L.append("")
    return "\n".join(L) + "\n"

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--catalogo", help="foto JSON local en vez de leer en vivo")
    ap.add_argument("--salida", default="docs", help="carpeta de salida")
    args = ap.parse_args()
    if args.catalogo:
        datos = json.loads(Path(args.catalogo).read_text())
    else:
        req = urllib.request.Request(URL, headers={"User-Agent": "chase-panel-llm"})
        with urllib.request.urlopen(req, timeout=60) as r:
            datos = json.loads(r.read())
    modelos = datos["data"] if isinstance(datos, dict) else datos
    if len(modelos) < 100:
        sys.exit(f"catalogo sospechosamente corto: {len(modelos)} modelos, no escribo")
    hoy = date.today().isoformat()
    salida = Path(args.salida)
    salida.mkdir(parents=True, exist_ok=True)
    (salida / "panel-llm-mensual.md").write_text(panel(modelos, "es", hoy))
    (salida / "panel-llm-mensual.en.md").write_text(panel(modelos, "en", hoy))
    print(f"panel generado: {len(modelos)} modelos, {hoy}")

if __name__ == "__main__":
    main()
