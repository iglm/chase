package desktop

// page is the embedded desktop UI: a real app shell, not a bare
// chat box. Top bar with actions (new chat, graph, tools,
// connectors, status, theme, font size, help), sidebar (search,
// main chat, view-only channels, parallel chats with rename and
// delete wired to the API), quick-action cards that send real
// deterministic prompts, a composer with dictation (browser speech
// recognition when available), strong-model toggle, copy buttons,
// session token meter and the local knowledge graph. Everything is
// embedded: no CDN, no external fonts, works offline on loopback.
// Parallel chats work in parallel for real: sending never blocks
// switching; each chat keeps its own pending state and a dot marks
// replies that arrived while you were in another chat.
const page = `<!doctype html><html lang="es"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Chase Desktop</title><style>
:root{--bg:#0e1411;--panel:#141c17;--panel2:#1a241d;--card:#1d2620;--line:#2b3d31;--txt:#eef3ee;--mut:#9fb3a4;--acc:#57b96e;--acc2:#245c36;--warn:#ffd54f;--bad:#e57373;--fs:16px}
body.light{--bg:#f2f5f0;--panel:#ffffff;--panel2:#eef3ee;--card:#ffffff;--line:#cfdccf;--txt:#16211a;--mut:#5b6f60;--acc:#2e8b47;--acc2:#dff0e2}
*{box-sizing:border-box}html,body{height:100%}body{font-family:system-ui,"Segoe UI",Arial,sans-serif;margin:0;background:var(--bg);color:var(--txt);font-size:var(--fs)}
button{font:inherit;cursor:pointer}button:focus-visible,input:focus-visible,textarea:focus-visible,select:focus-visible{outline:3px solid var(--warn);outline-offset:2px}
#app{display:flex;flex-direction:column;height:100vh;height:100dvh}
/* ---------- top bar ---------- */
header{display:flex;align-items:center;gap:10px;padding:8px 14px;background:var(--panel);border-bottom:1px solid var(--line);flex-wrap:wrap;z-index:30}
header .brand{display:flex;align-items:center;gap:10px;margin-right:auto}
header .brand b{font-size:19px;display:block;line-height:1.1}
header .brand small{color:var(--mut);font-size:12px}
.pill{display:inline-flex;align-items:center;gap:6px;border:1px solid var(--line);background:var(--panel2);color:var(--mut);
border-radius:999px;padding:5px 11px;font-size:12.5px}
.pill .led{width:9px;height:9px;border-radius:50%;background:var(--acc)}
.pill.off .led{background:var(--bad)}
.tbtn{border:1px solid var(--line);background:var(--panel2);color:var(--txt);border-radius:12px;padding:9px 13px;font-weight:600}
.tbtn:hover{border-color:var(--acc)}.tbtn.on{background:var(--acc2);border-color:var(--acc)}
.tbtn.primary{background:var(--acc);color:#07130b;border-color:var(--acc)}
#menuBtn{display:none}
/* ---------- layout ---------- */
#wrap{flex:1;display:flex;min-height:0}
aside{width:308px;flex:0 0 308px;background:var(--panel);border-right:1px solid var(--line);padding:14px 12px;
display:flex;flex-direction:column;gap:12px;overflow-y:auto}
.modelo-card{border:1px solid var(--line);background:var(--panel2);border-radius:15px;padding:12px;display:flex;flex-direction:column;gap:8px}
.modelo-card label{display:flex;flex-direction:column;gap:4px;font-size:12.5px;color:var(--mut);font-weight:600}
.modelo-card select{padding:9px;border-radius:10px;border:1px solid var(--line);background:var(--panel);color:var(--txt);font:inherit;width:100%}
.modelo-btns{display:flex;flex-wrap:wrap;gap:6px}
aside .sub{color:var(--mut);font-size:12.5px;margin:0 4px;line-height:1.45}
#buscar{width:100%;padding:11px 12px;border-radius:12px;border:1px solid var(--line);background:var(--panel2);color:var(--txt);font-size:15px}
aside h2{font-size:11.5px;letter-spacing:.09em;text-transform:uppercase;color:var(--mut);margin:6px 4px 2px}
.chat-row{display:flex;align-items:center;gap:2px}
.chat-item{display:flex;align-items:center;gap:8px;flex:1;min-width:0;text-align:left;background:transparent;border:0;color:var(--txt);
padding:10px;border-radius:12px;font-size:15px}
.chat-item:hover{background:var(--panel2)}.chat-item.active{background:var(--acc2)}
.chat-item .t{flex:1;min-width:0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.chat-item .hint{display:block;font-size:12px;color:var(--mut);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.iconbtn{border:0;background:transparent;color:var(--mut);border-radius:9px;padding:7px 8px;font-size:14px}
.iconbtn:hover{background:var(--panel2);color:var(--txt)}
.dot{width:9px;height:9px;border-radius:50%;background:var(--acc);flex:0 0 9px}
.spin{width:13px;height:13px;border:2px solid var(--line);border-top-color:var(--acc);border-radius:50%;animation:sp 1s linear infinite;flex:0 0 13px}
@keyframes sp{to{transform:rotate(360deg)}}
.bigbtn{width:100%;padding:12px;border-radius:13px;border:1px dashed var(--acc);background:var(--panel2);color:var(--txt);font-weight:700}
.bigbtn:hover{background:var(--acc2)}
.side-actions{display:grid;grid-template-columns:1fr 1fr;gap:8px}
.side-actions button{padding:11px 6px;border-radius:12px;border:1px solid var(--line);background:var(--panel2);color:var(--txt);font-weight:600;font-size:13.5px}
.side-actions button:hover{border-color:var(--acc)}
#tokens{margin-top:auto;border-top:1px solid var(--line);padding-top:10px;color:var(--mut);font-size:12.5px;line-height:1.5}
/* ---------- main ---------- */
main{flex:1;min-width:0;display:flex;flex-direction:column;padding:16px 20px 14px;overflow:hidden}
#titulo{font-size:23px;margin:0;font-weight:800}
#estado{color:var(--mut);font-size:13.5px;margin:3px 0 10px;line-height:1.45}
.view{display:none;flex:1;min-height:0;flex-direction:column}
.view.show{display:flex}
#log{display:flex;flex-direction:column;gap:12px;flex:1;overflow-y:auto;padding:6px 2px 14px}
.msg{padding:14px 16px;border-radius:17px;line-height:1.55;max-width:86%;white-space:pre-wrap;word-break:break-word;position:relative}
.me{align-self:flex-end;background:var(--acc2);border-bottom-right-radius:5px}
.chase{align-self:flex-start;background:var(--card);border:1px solid var(--line);border-bottom-left-radius:5px}
.msg code{background:rgba(127,127,127,.22);padding:1px 6px;border-radius:6px;font-size:.92em}
.msg pre{background:rgba(0,0,0,.28);padding:12px;border-radius:12px;overflow-x:auto;white-space:pre}
body.light .msg pre{background:#eef3ee}
.msg a{color:var(--acc)}
.meta{font-size:12px;color:var(--mut);margin-top:8px;display:flex;gap:10px;align-items:center;flex-wrap:wrap}
.copybtn{border:1px solid var(--line);background:transparent;color:var(--mut);border-radius:8px;padding:3px 9px;font-size:12px}
.copybtn:hover{color:var(--txt);border-color:var(--acc)}
/* quick actions */
#cards{margin:2px 0 12px}
#cards h3{font-size:12px;letter-spacing:.08em;text-transform:uppercase;color:var(--mut);margin:10px 0 7px}
.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(205px,1fr));gap:9px}
.card{text-align:left;border:1px solid var(--line);background:var(--card);color:var(--txt);border-radius:15px;padding:13px 14px;line-height:1.4}
.card:hover{border-color:var(--acc);transform:translateY(-1px)}
.card b{display:block;font-size:15px;margin-bottom:3px}.card span{color:var(--mut);font-size:12.5px}
.card .tag{float:right;font-size:11px;color:var(--acc);border:1px solid var(--acc);border-radius:999px;padding:1px 8px}
/* composer */
#composer{border:1px solid var(--line);background:var(--panel);border-radius:18px;padding:10px}
#composer textarea{width:100%;border:0;background:transparent;color:var(--txt);resize:none;font:inherit;font-size:16px;
min-height:48px;max-height:190px;padding:6px 8px}
#composer textarea:focus{outline:none}
.crow{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
.crow .sp{flex:1}
#cuenta{color:var(--mut);font-size:12px}
.cbtn{border:1px solid var(--line);background:var(--panel2);color:var(--txt);border-radius:11px;padding:8px 12px;font-weight:600;font-size:13.5px}
.cbtn.on{background:var(--acc2);border-color:var(--acc)}
.cbtn.rec{background:#5c2424;border-color:var(--bad)}
#enviar{border:0;border-radius:12px;background:var(--acc);color:#07130b;font-weight:800;padding:11px 24px;font-size:15.5px}
#enviar:disabled{opacity:.45;cursor:not-allowed}
/* graph + panel */
.tools{display:flex;gap:8px;flex-wrap:wrap;margin-bottom:10px}
.tools input,.tools select{padding:10px 12px;border-radius:11px;border:1px solid var(--line);background:var(--panel2);color:var(--txt)}
#grafoCanvas{width:100%;flex:1;min-height:320px;background:var(--panel);border:1px solid var(--line);border-radius:16px;cursor:grab;touch-action:none}
.info{background:var(--card);border:1px solid var(--line);border-radius:14px;padding:13px 15px;white-space:pre-wrap;line-height:1.55;margin-top:10px;overflow-y:auto}
#panelBody{flex:1;overflow-y:auto}
/* connectors / MCP manager */
#panelBody{white-space:normal}
.conn-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(270px,1fr));gap:10px}
.conn-card{border:1px solid var(--line);background:var(--panel2);border-radius:15px;padding:13px 14px;line-height:1.45}
.conn-card h3{margin:0 0 4px;font-size:15.5px}
.conn-card p{color:var(--mut);font-size:13px;margin:5px 0}
.conn-meta{display:flex;gap:6px;flex-wrap:wrap;margin:7px 0}
.badge{font-size:11.5px;border:1px solid var(--line);border-radius:999px;padding:2px 9px;color:var(--mut)}
.badge.ok{color:var(--acc);border-color:var(--acc)}
.badge.warn{color:var(--warn);border-color:var(--warn)}
.conn-actions{display:flex;gap:7px;flex-wrap:wrap;margin-top:10px}
.conn-actions button{padding:7px 11px;font-size:13px}
#connForm{display:none;border:1px solid var(--acc);background:var(--panel);border-radius:16px;padding:16px;margin-bottom:12px}
#connForm.show{display:block}
#connForm h3{margin:0 0 4px}
#connForm p{color:var(--mut);font-size:13.5px;line-height:1.5}
.conn-fields{display:grid;grid-template-columns:1fr 1fr;gap:10px}
.conn-fields label{font-size:13px;color:var(--mut);display:flex;flex-direction:column;gap:5px}
.conn-fields .full{grid-column:1/-1}
.conn-fields input,.conn-fields select,.conn-fields textarea{padding:10px 12px;border-radius:11px;border:1px solid var(--line);background:var(--panel2);color:var(--txt);font:inherit}
#connMsg{white-space:pre-wrap;line-height:1.55}
@media(max-width:820px){.conn-fields{grid-template-columns:1fr}}

/* help dialog */
dialog{border:1px solid var(--line);background:var(--panel);color:var(--txt);border-radius:18px;max-width:640px;width:92vw;padding:22px 26px;line-height:1.6}
dialog::backdrop{background:rgba(0,0,0,.55)}dialog h2{margin-top:0}dialog kbd{background:var(--panel2);border:1px solid var(--line);
border-bottom-width:3px;border-radius:6px;padding:1px 7px;font-family:inherit}
#toast{position:fixed;left:50%;bottom:26px;transform:translateX(-50%) translateY(80px);background:var(--acc2);color:var(--txt);
border:1px solid var(--acc);border-radius:13px;padding:11px 18px;font-weight:600;transition:transform .25s;z-index:60;max-width:92vw;text-align:center}
#toast.show{transform:translateX(-50%)}

/* ---------- inspector / dashboard / notas / paleta ---------- */
#inspector{width:300px;flex:0 0 300px;background:var(--panel);border-left:1px solid var(--line);
padding:14px;overflow-y:auto;display:none;flex-direction:column;gap:11px}
#inspector.show{display:flex}
#inspector h2{font-size:12px;letter-spacing:.09em;text-transform:uppercase;color:var(--mut);margin:4px 0 0}
.statgrid{display:grid;grid-template-columns:1fr 1fr;gap:8px}
.stat{background:var(--panel2);border:1px solid var(--line);border-radius:13px;padding:10px 11px}
.stat b{font-size:19px;display:block;line-height:1.15}.stat span{color:var(--mut);font-size:11.5px}
.kv{display:flex;justify-content:space-between;gap:10px;font-size:13px;padding:5px 0;border-bottom:1px dashed var(--line)}
.kv span{color:var(--mut)}.kv b{text-align:right;word-break:break-word}
.bar{height:9px;background:var(--panel2);border:1px solid var(--line);border-radius:99px;overflow:hidden}
.bar i{display:block;height:100%;background:var(--acc);width:0;transition:width .4s}
#dash{display:none;gap:8px;flex-wrap:wrap;margin:0 0 10px}
#dash.show{display:flex}
#dash .stat{flex:1;min-width:128px}
.msg h1,.msg h2,.msg h3{margin:.45em 0 .3em;line-height:1.25}
.msg h1{font-size:1.28em}.msg h2{font-size:1.16em}.msg h3{font-size:1.05em}
.msg ul,.msg ol{margin:.35em 0;padding-left:1.35em}.msg li{margin:.18em 0}
.msg blockquote{border-left:4px solid var(--acc);margin:.5em 0;padding:.25em .8em;color:var(--mut)}
.msg table{border-collapse:collapse;margin:.5em 0;max-width:100%;display:block;overflow-x:auto}
.msg th,.msg td{border:1px solid var(--line);padding:6px 9px;text-align:left}
.msg th{background:var(--panel2)}.msg hr{border:0;border-top:1px solid var(--line);margin:.7em 0}
body.compact .msg{padding:9px 12px}body.compact #log{gap:7px}
body.compact .card{padding:9px 11px}
.pin{color:var(--warn)}
#chips{display:none;gap:7px;flex-wrap:wrap;padding:4px 2px}
#chips.show{display:flex}
.chip{display:inline-flex;gap:7px;align-items:center;background:var(--panel2);border:1px solid var(--acc);
border-radius:99px;padding:4px 6px 4px 11px;font-size:12.5px}
.chip button{border:0;background:transparent;color:var(--bad);font-weight:800}
#slash{display:none;border:1px solid var(--line);background:var(--panel);border-radius:13px;margin-bottom:8px;overflow:hidden}
#slash.show{display:block}
#slash button{display:block;width:100%;text-align:left;border:0;background:transparent;color:var(--txt);padding:10px 13px}
#slash button:hover,#slash button.sel{background:var(--acc2)}
#slash small{color:var(--mut);display:block}
#drop{position:fixed;inset:14px;border:3px dashed var(--acc);border-radius:22px;background:rgba(10,20,13,.82);
color:#fff;display:none;align-items:center;justify-content:center;font-size:24px;font-weight:800;z-index:90;text-align:center;padding:20px}
#drop.show{display:flex}
.notas-wrap{flex:1;min-height:0;display:grid;grid-template-columns:minmax(230px,340px) 1fr;gap:12px}
#notasLista{overflow-y:auto;display:flex;flex-direction:column;gap:7px;padding-right:2px}
.nota{text-align:left;border:1px solid var(--line);background:var(--card);color:var(--txt);border-radius:13px;padding:11px 12px}
.nota:hover{border-color:var(--acc)}.nota.sel{border-color:var(--acc);background:var(--acc2)}
.nota b{display:block}.nota span{color:var(--mut);font-size:12px}
#notaLector{overflow-y:auto;background:var(--card);border:1px solid var(--line);border-radius:15px;padding:18px 20px;line-height:1.6}
#notaLector .msg{max-width:100%;border:0;background:transparent;padding:0}
dialog.wide{max-width:720px}
#paletaInput{width:100%;padding:13px;border-radius:12px;border:1px solid var(--line);
background:var(--panel2);color:var(--txt);font-size:16px}
#paletaLista{margin-top:10px;max-height:52vh;overflow-y:auto}
#paletaLista button{display:flex;gap:10px;width:100%;text-align:left;border:0;background:transparent;
color:var(--txt);padding:11px 12px;border-radius:11px;align-items:center}
#paletaLista button.sel,#paletaLista button:hover{background:var(--acc2)}
#paletaLista small{color:var(--mut);margin-left:auto}
.setrow{display:flex;align-items:center;gap:10px;padding:9px 0;border-bottom:1px dashed var(--line);flex-wrap:wrap}
.setrow label{flex:1;min-width:180px}.setrow select{padding:8px;border-radius:9px;
border:1px solid var(--line);background:var(--panel2);color:var(--txt)}
.swatches{display:flex;gap:8px}.sw{width:30px;height:30px;border-radius:50%;border:3px solid transparent;cursor:pointer}
.sw.sel{border-color:var(--txt)}
@media(max-width:1100px){#inspector{position:fixed;top:0;bottom:0;right:0;z-index:55;width:300px;box-shadow:0 0 60px rgba(0,0,0,.5)}}
@media(max-width:820px){.notas-wrap{grid-template-columns:1fr}#notasLista{max-height:34vh}}

@media(max-width:1280px){.tbtn{padding:8px 10px;font-size:13.5px}header{gap:7px}}
@media(max-width:820px){
 #menuBtn{display:inline-block}
 #btnTools,#btnConn,#btnStatus,#btnExportar,#btnAjustes,#btnMenos,#btnMas{display:none}
 header{padding:8px 10px;gap:6px}
 #dash{display:none!important}
 #log{min-height:190px}
 #cards{max-height:32vh;overflow-y:auto}
 .grid{grid-template-columns:1fr 1fr}
 aside{position:fixed;top:0;bottom:0;left:0;z-index:50;transform:translateX(-105%);transition:transform .25s;width:300px;box-shadow:0 0 60px rgba(0,0,0,.5)}
 aside.open{transform:none}
 main{padding:12px}.msg{max-width:97%}header .brand small{display:none}
 .tbtn{padding:8px 10px;font-size:13.5px}
}

/* ===== D1-D50: identidad Editorial Tabares Franco + estados ===== */
body.light{--bg:#FAF7F0;--panel:#FFFDF8;--panel2:#F3EDDF;--card:#FFFDF8;--line:#D8CDB4;--txt:#1E4634;--mut:#5A6B5E;--acc:#1E4634;--acc2:#E9E2CC;--warn:#B98A2F;--bad:#9C3B2E}
:root{--oro:#B98A2F;--serif:Georgia,'Iowan Old Style','Times New Roman',serif;--mono:ui-monospace,'Cascadia Mono',Consolas,monospace}
header .brand b,#titulo,.msg h1,.msg h2,.msg h3,dialog h2{font-family:var(--serif);letter-spacing:.01em}
header .brand b{border-bottom:2px solid var(--oro)}
.msg{max-width:min(86%,72ch);line-height:1.62}
.msg code,.msg pre,.msg table,#cuenta{font-family:var(--mono)}
.msg table{font-size:.92em}
button:disabled,input:disabled,textarea:disabled{opacity:.45;cursor:not-allowed}
button{transition:border-color .15s,background .15s,transform .15s}
#log{scroll-behavior:smooth}
@media (prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important;scroll-behavior:auto!important}.spin{animation:none!important}}
body.compact aside{gap:7px;padding:9px}body.compact .chat-item{padding:6px 8px;font-size:14px}
body.compact header{padding:5px 10px}body.compact .tbtn{padding:6px 9px}
body.compact main{padding:10px 14px}body.compact .stat{padding:7px 9px}
#inspector{position:relative}
#inspResize{position:absolute;left:0;top:0;bottom:0;width:7px;cursor:ew-resize}
#artefacto{display:none;border:1px solid var(--oro);border-radius:14px;padding:12px;background:var(--panel2)}
#artefacto.show{display:block}#artefacto h3{margin:0 0 8px;font-family:var(--serif)}
#artefacto table{border-collapse:collapse;width:100%;font-family:var(--mono);font-size:13px}
#artefacto th,#artefacto td{border:1px solid var(--line);padding:5px 7px}
#artefacto th{cursor:pointer;background:var(--panel)}
#artefacto td[contenteditable]{background:var(--card)}
#artefacto .tot{font-weight:800;color:var(--oro)}
.msg.plegado .msgbody{max-height:9em;overflow:hidden;mask-image:linear-gradient(#000 70%,transparent)}
.chip .dest{color:var(--oro);font-weight:700}
.card{position:relative}.card .ocultar{position:absolute;right:6px;bottom:4px;border:0;background:transparent;color:var(--mut);font-size:11px}
@media print{header,aside,#composer,#cards{display:none!important}main{padding:0}.msg{max-width:100%}}
</style></head><body><div id="app">
<header>
<button id="menuBtn" class="tbtn" aria-label="Abrir menú">☰</button>
<div class="brand">
<div><b>Chase Desktop</b><small>Local en tu computador · lo frecuente cuesta 0 tokens</small></div></div>
<span class="pill" id="salud"><span class="led"></span><span id="saludTxt">conectando…</span></span>
<button class="tbtn primary" id="btnNuevo">＋ Nuevo chat</button>
<button class="tbtn" id="btnGrafo">🕸 Grafo</button>
<button class="tbtn" id="btnTools">🧰 Herramientas</button>
<button class="tbtn" id="btnConn">🔌 Conectores</button>
<button class="tbtn" id="btnStatus">📊 Estado</button>
<button class="tbtn" id="btnNotas">📓 Notas</button>
<button class="tbtn" id="btnPaleta" title="Paleta de comandos (Ctrl+K)">⌘ Comandos</button>
<button class="tbtn" id="btnExportar" title="Descargar este chat en Markdown">⬇ Exportar</button>
<button class="tbtn" id="btnPanel" title="Panel de estado vivo y artefactos (Alt+P)">📌 Panel</button>
<button class="tbtn" id="btnEspacios" title="Espacios de trabajo guardados">🗂 Espacios</button>
<button class="tbtn" id="btnPapelera" title="Papelera de chats borrados, con restauración">🗑 Papelera</button>
<button class="tbtn" id="btnAjustes" title="Ajustes de la interfaz">⚙️</button>
<button class="tbtn" id="btnTema" title="Tema claro u oscuro" aria-label="Cambiar tema">🌙</button>
<button class="tbtn" id="btnMenos" title="Letra más pequeña" aria-label="Letra más pequeña">A−</button>
<button class="tbtn" id="btnMas" title="Letra más grande" aria-label="Letra más grande">A＋</button>
<button class="tbtn" id="btnAyuda">❓ Ayuda</button>
</header>
<div id="wrap">
<aside id="side">
<div class="modelo-card" aria-label="Proveedor y modelo activos">
<h2>Proveedor y modelo</h2>
<p class="sub" id="modeloActivo">Cargando estado…</p>
<label>Proveedor<select id="selProveedor" aria-label="Cambiar de proveedor"></select></label>
<label>Modelo diario<select id="selModelo" aria-label="Cambiar de modelo"></select></label>
<div class="modelo-btns">
<button class="cbtn" id="btnCambiarProveedor">Cambiar proveedor</button>
<button class="cbtn" id="btnCambiarModelo">Cambiar modelo</button>
<button class="cbtn" id="btnProbarApi">Probar conexión</button>
</div>
<p class="sub" id="modeloMsg" role="status"></p>
</div>
<p class="sub">Habla normal, sin comandos. Los chats paralelos responden al tiempo, cada uno en lo suyo.</p>
<input id="buscar" type="search" placeholder="🔎 Buscar chats y mensajes…" aria-label="Buscar chats">
<div><h2>Chat principal</h2><div id="principal"></div></div>
<div><h2>Canales · solo visualización</h2><div id="canales"></div></div>
<div><h2>Chats paralelos</h2><div id="paralelos"></div>
<button class="bigbtn" id="nuevo">＋ Nuevo chat paralelo</button></div>
<div><h2>Accesos rápidos</h2><div class="side-actions">
<button data-q="herramientas">🧰 Herramientas</button>
<button data-q="conectores">🔌 Conectores</button>
<button data-q="status">📊 Status y saldo</button>
<button data-q="qué puedes hacer">🐶 ¿Qué puedes hacer?</button>
<button data-q="estado de campo">🌱 Trabajo de campo</button>
<button data-q="estado trading">📈 Trading</button>
</div></div>
<div id="tokens">Sesión desktop: <b id="tokTotal">0</b> tokens de modelo.<br>Lo local y determinístico no gasta nada.</div>
</aside>
<main>
<h1 id="titulo">Chat principal</h1>
<div id="estado" role="status" aria-live="polite">Habla normal, sin comandos. Puedes cambiar de chat mientras otro responde: trabajan en paralelo.</div>

<section class="view show" id="viewChat">
<div id="dash" aria-label="Resumen vivo de Chase"></div>
<div id="log" aria-live="polite"></div>
<div id="cards">
<h3>⚡ Acciones rápidas · tocan y Chase trabaja a 0 tokens</h3>
<div class="grid" id="cardGrid"></div>
</div>
<div id="slash" role="listbox" aria-label="Plantillas rápidas"></div>
<div id="composer">
<div id="chips"></div>
<input type="file" id="archivo" multiple accept=".txt,.md,.markdown,.csv,.tsv,.json,.log,.py,.go,.js,.html,.css" hidden>
<textarea id="m" placeholder="Escríbele a Chase… (Enter envía · Shift+Enter baja de línea)" aria-label="Mensaje para Chase"></textarea>
<div class="crow">
<button class="cbtn" id="btnAdjuntar" title="Adjuntar un archivo de texto (o arrástralo a la ventana)">📎 Adjuntar</button>
<button class="cbtn" id="btnPlantillas" title="Plantillas de mensajes útiles">💡 Plantillas</button>
<button class="cbtn" id="btnMic" title="Dictar por voz si el navegador lo permite">🎙 Dictar</button>
<button class="cbtn" id="btnFuerte" title="Usar el modelo fuerte solo en este mensaje">💪 Modelo fuerte</button>
<button class="cbtn" id="btnLimpiar" title="Limpiar el texto escrito">🧹 Limpiar</button>
<button class="cbtn" id="btnInstruccion" title="Instrucción permanente solo para este chat/proyecto">📌 Instrucción del chat</button>
<span class="sp"></span><span id="cuenta">0 caracteres</span>
<button id="enviar">Enviar ➤</button>
</div></div>
</section>

<section class="view" id="viewNotas">
<div class="tools">
<input id="notasBuscar" type="search" placeholder="Buscar en tus notas del cerebro…" aria-label="Buscar notas" style="flex:1;min-width:180px">
<button class="cbtn" id="notasRecargar">↻ Recargar</button>
<button class="cbtn" id="notaPreguntar">🐶 Preguntar a Chase sobre esta nota</button>
<button class="cbtn" id="notaCopiar">📋 Copiar nota</button>
<button class="cbtn" id="notasVolver">💬 Volver al chat</button>
</div>
<div class="notas-wrap"><div id="notasLista"></div>
<div id="notaLector"><p style="color:var(--mut)">Elige una nota de la izquierda para leerla aquí, sin salir de Chase. Todo local, 0 tokens.</p></div></div>
</section>

<section class="view" id="viewGrafo">
<div class="tools">
<input id="grafoBuscar" type="search" placeholder="Buscar nodo…" aria-label="Buscar nodo" style="flex:1;min-width:170px">
<select id="grafoFiltro" aria-label="Filtrar nodos"><option value="">Todo</option><option value="nota">Notas</option>
<option value="etiqueta">Etiquetas</option><option value="faltante">Faltantes</option><option value="huerfana">Huérfanas</option></select>
<button class="cbtn" id="grafoZoomMenos">− Zoom</button>
<button class="cbtn" id="grafoZoomMas">＋ Zoom</button>
<button class="cbtn" id="grafoCentrar">◎ Centrar</button>
<button class="cbtn" id="grafoRecargar">↻ Recargar</button>
<button class="cbtn" id="grafoVolver">💬 Volver al chat</button>
</div>
<canvas id="grafoCanvas"></canvas>
<div class="info" id="grafoInfo">Cargando grafo local (0 tokens)…</div>
</section>

<section class="view" id="viewPanel">
<div class="tools">
<input id="panelFiltro" type="search" placeholder="Buscar: mcp, cli, correo, nube, git…" aria-label="Buscar conectores" style="flex:1;min-width:180px">
<button class="cbtn" id="panelAplicar">🔎 Buscar</button>
<button class="cbtn" id="connTodos">Todos</button>
<button class="cbtn" id="connSoloMcp">MCP</button>
<button class="cbtn" id="connSoloCli">CLI</button>
<button class="cbtn" id="btnConnNuevo" style="border-color:var(--acc)">＋ Incluir conector / MCP</button>
<button class="cbtn" id="panelVolver">💬 Volver al chat</button>
</div>
<div id="connForm">
<h3>🔌 Incluir un conector, MCP o CLI tuyo</h3>
<p>Se guarda solo en este computador y Chase lo puede usar en el chat, la terminal y Telegram.
<b>Nunca pegues aquí una clave o token:</b> escribe solo el <b>nombre</b> de la variable donde vive
(ej. <code>MI_MCP_TOKEN</code>). Las herramientas MCP que actúan y los CLI siempre piden tu sí antes de ejecutar.</p>
<div class="conn-fields">
<label>Nombre visible<input id="cfNombre" placeholder="Mi MCP de archivos"></label>
<label>Id corto (minúsculas)<input id="cfId" placeholder="mi-mcp"></label>
<label>Tipo<select id="cfTipo">
<option value="mcp-http">MCP por internet / red (HTTP)</option>
<option value="mcp-stdio">MCP local (programa en este equipo)</option>
<option value="cli">CLI local (programa instalado)</option>
<option value="api">Conector API (URL)</option>
</select></label>
<label id="cfUrlWrap">URL<input id="cfUrl" placeholder="https://ejemplo.com/mcp"></label>
<label id="cfCmdWrap" style="display:none">Comando (un solo programa, sin shell)<input id="cfCmd" placeholder="npx"></label>
<label id="cfArgsWrap" style="display:none">Argumentos, uno por línea<textarea id="cfArgs" rows="3" placeholder="-y&#10;@modelcontextprotocol/server-filesystem&#10;/ruta/de/tu/carpeta"></textarea></label>
<label>Variable del token (solo el nombre, opcional)<input id="cfTokenEnv" placeholder="MI_MCP_TOKEN"></label>
<label>Herramientas permitidas MCP (opcional, separadas por coma)<input id="cfTools" placeholder="list_files, read_file"></label>
<label class="full">Descripción (opcional)<input id="cfDesc" placeholder="Para qué sirve"></label>
<label><span><input type="checkbox" id="cfActivo" checked style="width:20px;height:20px;vertical-align:middle"> Activado al guardar</span></label>
</div>
<div class="conn-actions">
<button class="cbtn" id="cfGuardar" style="border-color:var(--acc)">💾 Guardar en este computador</button>
<button class="cbtn" id="cfCancelar">Cancelar</button>
</div>
<p id="cfMsg" role="status"></p>
</div>
<div class="info" id="connMsg" style="display:none"></div>
<div class="info" id="panelBody">Cargando…</div>
</section>
</main>
<aside id="inspector" aria-label="Panel de estado vivo y artefactos"><div id="inspResize" title="Arrastra para redimensionar el panel"></div>
<section id="artefacto" aria-label="Artefacto"><h3 id="artTitulo">Artefacto</h3><div id="artBody"></div><div class="conn-actions"><button class="cbtn" id="artCsv">⬇ CSV</button><button class="cbtn" id="artSvg">⬇ Gráfico SVG</button><button class="cbtn" id="artCerrar">Cerrar artefacto</button></div></section>
<h2>📌 Estado vivo · 0 tokens</h2>
<div class="statgrid" id="inspStats"></div>
<div><h2>Tokens de hoy</h2><div class="bar" style="margin-top:7px"><i id="inspBar"></i></div>
<div class="kv"><span>Usados / límite diario</span><b id="inspTok">—</b></div></div>
<div><h2>Modelo</h2><div id="inspModelo"></div></div>
<div><h2>Cerebro y chats</h2><div id="inspCerebro"></div></div>
<button class="bigbtn" id="inspRefrescar">↻ Actualizar panel</button>
<button class="bigbtn" id="inspNotas">📓 Abrir mis notas</button>
<button class="bigbtn" id="inspGrafo">🕸 Ver grafo</button>
<div><h2>🧠 Memoria (cerebro, solo lectura aquí)</h2><div id="inspMemoria"><p class="sub">Pulsa actualizar para ver tus notas recientes con fecha y origen.</p></div></div>
<p class="sub">El panel lee el estado real de este Chase en tu computador. Nunca muestra claves.</p>
</aside>
</div></div>
<div id="drop">📎 Suelta el archivo de texto y Chase lo adjunta al mensaje</div>

<dialog id="ayuda"><h2>🐶 Chase Desktop, sin enredos</h2>
<p><b>Habla normal.</b> No necesitas comandos: escribe como le hablarías a una persona. Lo frecuente
(cálculos, tus archivos, gráficos, estado) lo hacen las herramientas locales a <b>0 tokens</b>; el modelo
solo entra cuando hace falta redactar o razonar, y cada respuesta dice su ruta y sus tokens.</p>
<p><b>Botones de arriba:</b> nuevo chat paralelo, grafo de tu conocimiento, herramientas, conectores,
estado y saldo, tema claro/oscuro y tamaño de letra.</p>
<p><b>Chats paralelos:</b> varios temas al tiempo sin cruzarse; el punto verde avisa respuestas nuevas y
puedes renombrar ✏️ o borrar 🗑 cada chat paralelo. Los canales (Telegram, WhatsApp, terminal) aquí
son solo visualización.</p>
<p><b>Atajos:</b> <kbd>Enter</kbd> envía · <kbd>Shift</kbd>+<kbd>Enter</kbd> baja de línea ·
<kbd>Ctrl</kbd>+<kbd>K</kbd> paleta de comandos · <kbd>Alt</kbd>+<kbd>N</kbd> chat nuevo · <kbd>Alt</kbd>+<kbd>G</kbd> grafo · <kbd>Alt</kbd>+<kbd>O</kbd> notas · <kbd>Alt</kbd>+<kbd>P</kbd> panel. Escribe <kbd>/</kbd> en el mensaje para plantillas y arrastra un archivo de texto para adjuntarlo.</p>
<p><b>Privacidad:</b> esta pantalla solo escucha en tu propio computador (127.0.0.1) y pide un token
secreto de sesión en cada llamada. Nada de esto sale a internet por sí solo.</p>
<form method="dialog"><button class="tbtn primary" style="width:100%">Entendido, a trabajar</button></form>
</dialog>
<dialog id="paleta" class="wide"><h2>⌘ Paleta de comandos</h2>
<input id="paletaInput" type="search" placeholder="Escribe: notas, grafo, gráfico, status, un chat…" aria-label="Buscar comando">
<div id="paletaLista"></div>
<p style="color:var(--mut);font-size:13px">↑ ↓ para moverte · Enter para ejecutar · Esc para cerrar</p>
</dialog>
<dialog id="ajustes"><h2>⚙️ Ajustes de Chase Desktop</h2>
<div class="setrow"><label>Tema</label>
<button class="cbtn" id="setClaro">☀️ Claro</button><button class="cbtn" id="setOscuro">🌙 Oscuro</button><button class="cbtn" id="setSistema">🖥 Sistema</button></div>
<div class="setrow"><label>Color de acento</label><div class="swatches" id="swatches"></div></div>
<div class="setrow"><label>Vista compacta (más mensajes en pantalla)</label>
<input type="checkbox" id="setCompacto" style="width:22px;height:22px"></div>
<div class="setrow"><label>Enter envía el mensaje (si no, Ctrl+Enter)</label>
<input type="checkbox" id="setEnter" checked style="width:22px;height:22px"></div>
<div class="setrow"><label>Mostrar resumen vivo y acciones rápidas</label>
<input type="checkbox" id="setCards" checked style="width:22px;height:22px"></div>
<div class="setrow"><label>Tamaño de letra</label>
<button class="cbtn" id="setMenos">A−</button><b id="setFs">16</b><button class="cbtn" id="setMas">A＋</button></div>
<div class="setrow"><label>Acciones rápidas ocultas («no sugerir esto»)</label><button class="cbtn" id="setRestaurarCards">Restaurar todas</button></div>
<p style="color:var(--mut)">Los ajustes se guardan solo en este computador.</p>
<form method="dialog"><button class="tbtn primary" style="width:100%">Guardar y cerrar</button></form>
</dialog>
<div id="toast" role="status"></div>
<script>
const TOKEN='__TOKEN__';
let active='desktop:local',chats={},pending={},unread={},localMsgs={},fuerte=false,tokSesion=0,view='chat';
let pins=new Set();try{pins=new Set(JSON.parse(localStorage.getItem('chase-pins')||'[]'))}catch(e){}
let adjuntos=[],ultimoUser={},abortActual=null,prefs={enter:true,cards:true,compacto:false};
try{Object.assign(prefs,JSON.parse(localStorage.getItem('chase-prefs')||'{}'))}catch(e){}
function guardarPrefs(){try{localStorage.setItem('chase-prefs',JSON.stringify(prefs))}catch(e){}}
const $=id=>document.getElementById(id);
const log=$('log'),m=$('m');
async function api(path,opt){opt=opt||{};opt.headers=Object.assign({'X-Chase-Token':TOKEN,'Content-Type':'application/json'},opt.headers||{});
const r=await fetch(path,opt);if(!r.ok)throw new Error(await r.text());return r.json()}

/*D-PURE-START*/
/* Funciones puras D13/D15/D16/D19/D21/D25/D29/D42/D45/D50: sin DOM,
   probadas en Node extrayendo este bloque (ver pruebas/). */
function dNum(v){if(typeof v==='number')return v;let t=String(v==null?'':v).trim().replace(/\$/g,'').replace(/\s/g,'');
 if(!t)return NaN;
 if(t.includes(',')&&t.includes('.'))t=t.replace(/\./g,'').replace(',','.');
 else if(t.includes(','))t=/^-?\d{1,3}(,\d{3})+$/.test(t)?t.replace(/,/g,''):t.replace(',','.');
 return Number(t)}
function dParseTable(text){const rows=[];for(const line of String(text||'').split('\n')){
  if(!/^\s*\|.*\|\s*$/.test(line))continue;
  const cells=line.trim().replace(/^\||\|$/g,'').split('|').map(c=>c.trim());
  if(cells.every(c=>/^:?-{2,}:?$/.test(c)))continue;rows.push(cells)}
 return rows.length>=2?{head:rows[0],rows:rows.slice(1)}:null}
function dTotals(tab){return tab.head.map((h,i)=>{let sum=0,any=false;
  for(const r of tab.rows){const n=dNum(r[i]);if(!isNaN(n)){sum+=n;any=true}}
  return any?Math.round(sum*1e6)/1e6:null})}
function dSortRows(tab,col,asc){const rows=tab.rows.slice().sort((a,b)=>{
  const x=dNum(a[col]),y=dNum(b[col]);
  const c=(!isNaN(x)&&!isNaN(y))?x-y:String(a[col]).localeCompare(String(b[col]),'es');
  return asc?c:-c});return{head:tab.head,rows:rows}}
function dCSV(tab){const q=v=>{v=String(v==null?'':v);return /[",\n;]/.test(v)?'"'+v.replace(/"/g,'""')+'"':v};
 return [tab.head].concat(tab.rows).map(r=>r.map(q).join(',')).join('\n')}
function dChartSVG(tab,labelCol,valCol){const W=520,H=300,base=H-40,top=24;
 const vals=tab.rows.map(r=>dNum(r[valCol])).filter(v=>!isNaN(v));
 const max=Math.max(0,...vals),min=Math.min(0,...vals),span=(max-min)||1;
 const y=v=>base-(v-min)/span*(base-top),bw=Math.max(8,(W-70)/Math.max(1,tab.rows.length)-10);
 let out='<svg xmlns="http://www.w3.org/2000/svg" width="'+W+'" height="'+H+'" role="img" aria-label="Gráfico de barras, eje desde cero">';
 out+='<line x1="50" y1="'+y(0)+'" x2="'+(W-10)+'" y2="'+y(0)+'" stroke="#888"/>';
 out+='<text x="4" y="'+(y(0)+4)+'" font-size="11">0</text>';
 out+='<text x="4" y="'+(y(max)+4)+'" font-size="11">'+max+'</text>';
 tab.rows.forEach((r,i)=>{const v=dNum(r[valCol]);if(isNaN(v))return;
  const x=56+i*(bw+10),h=Math.abs(y(v)-y(0));
  out+='<rect x="'+x+'" y="'+Math.min(y(v),y(0))+'" width="'+bw+'" height="'+h+'" fill="#1E4634"/>';
  out+='<text x="'+x+'" y="'+(H-22)+'" font-size="11">'+dEsc(r[labelCol])+'</text>';
  out+='<text x="'+x+'" y="'+(Math.min(y(v),y(0))-4)+'" font-size="11">'+v+'</text>'});
 return out+'</svg>'}
function dEsc(t){return String(t==null?'':t).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;')}
function dExportHTML(title,turns){let b='<!doctype html><html lang="es"><meta charset="utf-8"><title>'+dEsc(title)+'</title>';
 b+='<style>body{font-family:Georgia,serif;background:#FAF7F0;color:#1E4634;max-width:72ch;margin:2em auto;padding:0 1em}h1{border-bottom:2px solid #B98A2F}pre{white-space:pre-wrap}</style>';
 b+='<h1>'+dEsc(title)+'</h1><p>Exportado desde Chase Desktop · cifras y fuentes tal cual estaban en el chat.</p>';
 for(const t of turns)b+='<h2>'+dEsc(t.who)+'</h2><pre>'+dEsc(t.text)+'</pre>';
 return b+'</html>'}
function dEstimateTokens(text){const t=String(text||'');if(!t)return 0;
 return Math.max(1,Math.ceil(t.length/4))}
function dDestino(nombre){const ext=(String(nombre).split('.').pop()||'').toLowerCase();
 if(['csv','tsv','json'].includes(ext))return'datos → análisis';
 if(['md','markdown','txt','log'].includes(ext))return'nota → biblioteca';
 if(['py','go','js','html','css'].includes(ext))return'código → revisión';
 return'archivo → análisis'}
function dDedupeAdjuntos(lista,nuevo){const clave=a=>a.nombre+'|'+a.texto.length+'|'+a.texto.slice(0,64);
 return lista.some(a=>clave(a)===clave(nuevo))}
function dFillTemplate(tpl,valores){return String(tpl).replace(/\{\{\s*([\wáéíóúñ ]+?)\s*\}\}/gi,
 (m,k)=>{const v=valores[k.trim()];return v==null?m:String(v)})}
function dTemplateVars(tpl){const out=[];String(tpl).replace(/\{\{\s*([\wáéíóúñ ]+?)\s*\}\}/gi,
 (m,k)=>{k=k.trim();if(!out.includes(k))out.push(k);return m});return out}
function dPushVersion(plantilla,texto,cuando){const p=Object.assign({},plantilla);
 p.versiones=(p.versiones||[]).concat([{texto:p.texto,cuando:cuando}]);p.texto=texto;return p}
function dBranchPrompt(titulo,texto){return '[Rama desde «'+titulo+'»] Contexto citado:\n'+
 String(texto).slice(0,4000)+'\n\nEn esta rama quiero explorar: '}
function dPurgeTrash(papelera,ahora,dias){const lim=ahora-(dias||30)*86400000;
 return (papelera||[]).filter(x=>x.borrado>=lim)}
function dValidWorkspace(w){return !!(w&&typeof w.nombre==='string'&&w.nombre.trim()&&
 typeof w.chat==='string'&&['chat','notas','grafo','panel'].includes(w.view||'chat'))}
function dApplyInstruction(instruccion,mensaje){const i=String(instruccion||'').trim();
 return i?('[Instrucción permanente de este chat: '+i+']\n\n'+mensaje):mensaje}
function dContrast(hex1,hex2){const lum=h=>{const c=h.replace('#','');
  const f=i=>{const v=parseInt(c.substr(i,2),16)/255;return v<=0.03928?v/12.92:Math.pow((v+0.055)/1.055,2.4)};
  return 0.2126*f(0)+0.7152*f(2)+0.0722*f(4)};
 const a=lum(hex1),b=lum(hex2);return (Math.max(a,b)+0.05)/(Math.min(a,b)+0.05)}
/*D-PURE-END*/

function esc(t){const d=document.createElement('div');d.textContent=t||'';return d.innerHTML}
let toastT;function toast(t){const el=$('toast');el.textContent=t;el.classList.add('show');
clearTimeout(toastT);toastT=setTimeout(()=>el.classList.remove('show'),3400)}
/* safe markdown-lite: escape first, then bold/code/links/blocks */
function inlineMd(s){const BT=String.fromCharCode(96);
 s=s.replace(new RegExp(BT+'([^'+BT+'\n]+)'+BT,'g'),'<code>$1</code>');
 s=s.replace(/\*\*([^*\n]+)\*\*/g,'<b>$1</b>');
 s=s.replace(/(^|[^*])\*([^*\n]+)\*/g,'$1<i>$2</i>');
 s=s.replace(/\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)/g,'<a href="$2" target="_blank" rel="noopener noreferrer">$1</a>');
 s=s.replace(/(^|[\s(])(https?:\/\/[^\s<]+)/g,'$1<a href="$2" target="_blank" rel="noopener noreferrer">$2</a>');
 return s}
function md(t){const BT=String.fromCharCode(96);const blocks=[];
 let src=String(t||'').replace(new RegExp(BT+BT+BT+'[a-zA-Z]*\\n?([\\s\\S]*?)'+BT+BT+BT,'g'),
  (a,c)=>{blocks.push('<pre>'+esc(c)+'</pre>');return '\u0001'+(blocks.length-1)+'\u0001'});
 const lines=src.split('\n');let out='',list=null,table=null;
 const closeList=()=>{if(list){out+='</'+list+'>';list=null}};
 const closeTable=()=>{if(table){out+='</tbody></table>';table=null}};
 for(const raw of lines){const line=raw.replace(/\s+$/,'');
  const ph=line.trim().match(/^\u0001(\d+)\u0001$/);
  if(ph){closeList();closeTable();out+=blocks[+ph[1]];continue}
  if(/^\s*\|.*\|\s*$/.test(line)){
   const cells=line.trim().replace(/^\||\|$/g,'').split('|').map(c=>inlineMd(esc(c.trim())));
   if(cells.every(c=>/^:?-{2,}:?$/.test(c.replace(/<[^>]+>/g,''))))continue;
   if(!table){closeList();out+='<table><thead><tr>'+cells.map(c=>'<th>'+c+'</th>').join('')+'</tr></thead><tbody>';table=1}
   else out+='<tr>'+cells.map(c=>'<td>'+c+'</td>').join('')+'</tr>';
   continue}
  closeTable();
  let mm;
  if(mm=line.match(/^(#{1,3})\s+(.*)$/)){closeList();const n=mm[1].length;
   out+='<h'+n+'>'+inlineMd(esc(mm[2]))+'</h'+n+'>'}
  else if(/^\s*(-{3,}|\*{3,})\s*$/.test(line)){closeList();out+='<hr>'}
  else if(mm=line.match(/^\s*>\s?(.*)$/)){closeList();out+='<blockquote>'+inlineMd(esc(mm[1]))+'</blockquote>'}
  else if(mm=line.match(/^\s*[-*•]\s+(.*)$/)){if(list!=='ul'){closeList();out+='<ul>';list='ul'}
   out+='<li>'+inlineMd(esc(mm[1]))+'</li>'}
  else if(mm=line.match(/^\s*\d+[.)]\s+(.*)$/)){if(list!=='ol'){closeList();out+='<ol>';list='ol'}
   out+='<li>'+inlineMd(esc(mm[1]))+'</li>'}
  else if(line.trim()===''){closeList();out+='<br>'}
  else{closeList();out+=inlineMd(esc(line))+'<br>'}}
 closeList();closeTable();
 return out.replace(/(<br>)+$/,'')}
/* ---------- views ---------- */
function show(v){view=v;
 $('viewChat').classList.toggle('show',v==='chat');
 $('viewGrafo').classList.toggle('show',v==='grafo');
 $('viewPanel').classList.toggle('show',v==='panel');
 $('viewNotas').classList.toggle('show',v==='notas');
 $('btnNotas').classList.toggle('on',v==='notas');
 $('btnGrafo').classList.toggle('on',v==='grafo');
 if(v==='chat'){const c=chats[active];$('titulo').textContent=c?c.title:'Chat principal';
  $('estado').textContent=(c&&c.readonly)?'Canal, solo visualización: aquí ves el hilo; para hablar usa ese canal o un chat paralelo.'
  :'Habla normal, sin comandos. Puedes cambiar de chat mientras otro responde: trabajan en paralelo.'}
 if(window.innerWidth<=820)$('side').classList.remove('open')}
/* ---------- sidebar ---------- */
function item(c){
 const row=document.createElement('div');row.className='chat-row';
 const b=document.createElement('button');b.className='chat-item'+(c.id===active?' active':'');
 let mark='';if(pending[c.id])mark='<span class="spin" title="Respondiendo"></span>';
 else if(unread[c.id])mark='<span class="dot" title="Novedades sin leer"></span>';
 const hint=c.kind==='canal'?'Conversación del canal, solo visualización':(c.preview||'');
 b.innerHTML='<span class="t">'+esc(c.title)+(hint?'<span class="hint">'+esc(hint)+'</span>':'')+'</span>'+mark;
 b.onclick=()=>{show('chat');openChat(c.id)};
 row.appendChild(b);
 if(c.kind==='paralelo'){
  const pin=document.createElement('button');pin.className='iconbtn'+(pins.has(c.id)?' pin':'');
  pin.textContent=pins.has(c.id)?'⭐':'☆';pin.title=pins.has(c.id)?'Desfijar chat':'Fijar chat arriba';
  pin.onclick=ev=>{ev.stopPropagation();pins.has(c.id)?pins.delete(c.id):pins.add(c.id);
   try{localStorage.setItem('chase-pins',JSON.stringify(Array.from(pins)))}catch(e){}loadList()};
  row.appendChild(pin);
  const rn=document.createElement('button');rn.className='iconbtn';rn.textContent='✏️';rn.title='Renombrar chat';
  rn.onclick=async ev=>{ev.stopPropagation();const t=prompt('Nombre del chat:',c.title);if(!t||!t.trim())return;
   try{await api('/api/chats/rename',{method:'POST',body:JSON.stringify({id:c.id,title:t.trim()})});
   toast('Chat renombrado.');loadList();if(active===c.id)$('titulo').textContent=t.trim()}
   catch(e){toast('No pude renombrar: '+e)}};
  const del=document.createElement('button');del.className='iconbtn';del.textContent='🗑';del.title='Borrar chat paralelo';
  del.onclick=async ev=>{ev.stopPropagation();
   if(!confirm('¿Mover el chat «'+c.title+'» a la papelera? Podrás restaurarlo 30 días desde 🗑 Papelera.'))return;
   try{try{const full=await api('/api/chats?id='+encodeURIComponent(c.id));
     guardarEnPapelera({titulo:c.title,turns:full.turns||[],summary:full.summary||'',borrado:Date.now()})}catch(e){}
   await api('/api/chats/delete',{method:'POST',body:JSON.stringify({id:c.id})});
   delete localMsgs[c.id];toast('Chat en la papelera (30 días para restaurarlo).');
   if(active===c.id){active='desktop:local'}loadList().then(()=>openChat(active))}
   catch(e){toast('No pude borrar: '+e)}};
  row.appendChild(rn);row.appendChild(del)}
 return row}
function renderList(data){chats={};
 const fill=(id,arr)=>{const el=$(id);el.innerHTML='';
  (arr||[]).forEach(c=>{chats[c.id]=c;el.appendChild(item(c))});
  if(!(arr||[]).length)el.innerHTML='<p class="sub">Sin chats aquí todavía.</p>'};
 if(data.paralelos)data.paralelos.sort((a,b)=>(pins.has(b.id)?1:0)-(pins.has(a.id)?1:0));
 fill('principal',data.principal);fill('canales',data.canales);fill('paralelos',data.paralelos);
 syncComposer()}
async function loadList(){const q=$('buscar').value.trim();
 try{renderList(await api('/api/chats'+(q?'?q='+encodeURIComponent(q):'')))}catch(e){}}
function syncComposer(){const ro=!!(chats[active]&&chats[active].readonly);
 m.disabled=ro;$('enviar').disabled=ro;
 m.placeholder=ro?'Este canal es solo visualización en desktop. Crea un chat paralelo para hablar aquí.'
 :'Escríbele a Chase… (Enter envía · Shift+Enter baja de línea)'}
/* ---------- messages ---------- */
function add(t,cls,meta){const d=document.createElement('div');d.className='msg '+cls;
 const body=document.createElement('div');body.className='msgbody';body.innerHTML=cls==='chase'?md(t):esc(t);d.appendChild(body);
 const bar=document.createElement('div');bar.className='meta';
 if(meta){const s=document.createElement('span');s.textContent=meta;bar.appendChild(s)}
 const cp=document.createElement('button');cp.className='copybtn';cp.textContent='📋 Copiar';
 cp.onclick=()=>{navigator.clipboard&&navigator.clipboard.writeText(t).then(()=>toast('Copiado.'),
  ()=>toast('El navegador no dejó copiar.'))};
 bar.appendChild(cp);
 if(cls==='chase'&&window.speechSynthesis){const sp=document.createElement('button');
  sp.className='copybtn';sp.textContent='🔊 Escuchar';
  sp.onclick=()=>{speechSynthesis.cancel();
   const u=new SpeechSynthesisUtterance(t.replace(/[#*>|]/g,' '));u.lang='es-CO';speechSynthesis.speak(u)};
  bar.appendChild(sp)}
 if(cls==='me'){const ed=document.createElement('button');ed.className='copybtn';
  ed.textContent='✏️ Editar y reenviar';
  ed.onclick=()=>{m.value=t;cuenta();m.focus()};bar.appendChild(ed)}
 if(cls==='chase'&&ultimoUser[active]){const rg=document.createElement('button');
  rg.className='copybtn';rg.textContent='↻ Regenerar';
  rg.onclick=()=>send(ultimoUser[active]);bar.appendChild(rg)}
 const dl=document.createElement('button');dl.className='copybtn';dl.textContent='⬇ Descargar';
 dl.onclick=()=>descargarTexto('chase-mensaje.md',t,'text/markdown');bar.appendChild(dl);
 if(t.length>1200){const fold=document.createElement('button');fold.className='copybtn';
  fold.textContent='▾ Plegar';d.classList.add('plegado');
  fold.onclick=()=>{d.classList.toggle('plegado');
   fold.textContent=d.classList.contains('plegado')?'▾ Desplegar':'▴ Plegar'};bar.appendChild(fold)}
 const br=document.createElement('button');br.className='copybtn';br.textContent='🌿 Ramificar';
 br.title='Nuevo chat paralelo con este mensaje citado como contexto, sin contaminar este hilo';
 br.onclick=()=>ramificar(t);bar.appendChild(br);
 const tab=dParseTable(t);
 if(tab){const tb=document.createElement('button');tb.className='copybtn';
  tb.textContent='🧮 Tabla viva / gráfico';
  tb.onclick=()=>abrirArtefacto(tab);bar.appendChild(tb)}
 d.appendChild(bar);
 const cercaFondo=log.scrollHeight-log.scrollTop-log.clientHeight<240;
 log.appendChild(d);
 if(cercaFondo||cls==='me')d.scrollIntoView({behavior:'smooth',block:'end'});
 return d}
async function openChat(id){active=id;unread[id]=false;show('chat');
 log.innerHTML='';
 try{const full=await api('/api/chats?id='+encodeURIComponent(id));
  if(full.summary)add('Resumen de lo anterior:\n'+full.summary,'chase');
  (full.turns||[]).forEach(t=>{add(t.user,'me');add(t.assistant,'chase',t.route?'ruta '+t.route:'')});
  (localMsgs[id]||[]).forEach(x=>add(x.t,x.cls,x.meta));
  if((!full.turns||!full.turns.length)&&!(localMsgs[id]||[]).length)
   add('Hola. Soy Chase 🐶 Pregúntame normal, sin comandos, o toca una acción rápida de abajo: '+
   'herramientas, gráficos, trabajo de campo, estado… Lo frecuente cuesta 0 tokens.','chase');
 }catch(e){add('No pude cargar este chat: '+e,'chase')}
 $('cards').style.display=(prefs.cards&&log.children.length<=3)?'block':'none';
 $('dash').classList.toggle('show',!!prefs.cards&&log.children.length<=3);
 loadList()}
async function send(q){q=(q||'').trim();
 if(adjuntos.length){q=(q||'Analiza este archivo adjunto y dime lo importante.')+
  adjuntos.map(a=>'\n\n--- Archivo adjunto: '+a.nombre+' ---\n'+a.texto).join('');
  adjuntos=[];pintarChips()}
 if(!q)return;const id=active;ultimoUser[id]=q;
 q=dApplyInstruction(instrucciones[id],q);borrarBorrador(id);
 if(chats[id]&&chats[id].readonly){toast('Este canal es solo visualización.');return}
 show('chat');m.value='';cuenta();add(q,'me');$('cards').style.display='none';
 const wait=add('Chase está trabajando… 🐾','chase');
 const t0=Date.now();const reloj=setInterval(()=>{const b=wait.querySelector('div');
  if(b)b.textContent='Chase está trabajando… 🐾 '+Math.round((Date.now()-t0)/1000)+' s'},1000);
 const cancel=document.createElement('button');cancel.className='copybtn';
 cancel.textContent='⏹ Cancelar espera';
 cancel.onclick=()=>{if(abortActual)abortActual.abort()};
 wait.querySelector('.meta').appendChild(cancel);
 pending[id]=(pending[id]||0)+1;loadList();
 abortActual=new AbortController();
 try{const j=await api('/api/chat',{method:'POST',signal:abortActual.signal,
   body:JSON.stringify({chat_id:id,message:q,strong:fuerte})});
  const meta='ruta '+j.route+' · '+(j.input||0)+'+'+(j.output||0)+' tokens';
  tokSesion+=(j.input||0)+(j.output||0);$('tokTotal').textContent=tokSesion.toLocaleString('es-CO');
  if(active===id){wait.remove();add(j.text||'Sin respuesta','chase',meta)}
  else{wait.remove();unread[id]=true;(localMsgs[id]=localMsgs[id]||[]).push({t:j.text,cls:'chase',meta:meta});
   toast('Chase respondió en otro chat.')}
 }catch(e){const t=(e&&e.name==='AbortError')
   ?'Cancelaste la espera en esta pantalla. Chase puede terminar por detrás; el hilo guardado manda.'
   :'Error local: '+e;
  if(active===id){wait.remove();add(t,'chase')}
  else{wait.remove();unread[id]=true;(localMsgs[id]=localMsgs[id]||[]).push({t:t,cls:'chase'})}}
 clearInterval(reloj);pending[id]--;if(pending[id]<=0)delete pending[id];
 loadList();cargarStatus();m.focus()}
/* ---------- quick action cards: real prompts ---------- */
const CARDS=[
 ['🧰','Herramientas locales','Todo lo que hace a 0 tokens','herramientas'],
 ['📊','Status y saldo','Modelo, tokens y saldo vivo','status'],
 ['🔌','Conectores / MCP / CLI','Qué puede conectar y cómo','conectores'],
 ['🌱','Trabajo de campo','Excel, visitas y viáticos','estado de campo'],
 ['📈','Trading (opcional)','Paper y análisis local','estado trading'],
 ['₿','Estado de Binance','Solo lectura, retiros bloqueados','estado de binance'],
 ['📊','Gráfico de barras','Ejemplo listo, SVG local','grafica de barras: Café=120, Plátano=80, Maíz=45'],
 ['🥧','Gráfico de torta','Porcentajes a 0 tokens','grafica de torta: Café=60, Plátano=40'],
 ['☕','Convertir cargas','Unidades cafeteras','convierte 2 cargas a kilos'],
 ['🕸','Grafo en el chat','Resumen de tu conocimiento','grafo'],
 ['🧪','Backtest de ejemplo','Estrategia JSON, sin dinero','backtest ejemplo'],
 ['🐶','¿Qué puedes hacer?','El mapa completo, en natural','qué puedes hacer']];
let cardsOcultas=new Set();try{cardsOcultas=new Set(JSON.parse(localStorage.getItem('chase-cards-ocultas')||'[]'))}catch(e){}
function pintarCards(){$('cardGrid').innerHTML='';
 CARDS.forEach(c=>{if(cardsOcultas.has(c[1]))return;
  const b=document.createElement('button');b.className='card';
  b.innerHTML='<span class="tag">0 tokens</span><b>'+c[0]+' '+esc(c[1])+'</b><span>'+esc(c[2])+'</span>';
  const oc=document.createElement('span');oc.className='ocultar';oc.textContent='no sugerir esto ✕';
  oc.title='Ocultar esta sugerencia (se restaura en Ajustes)';
  oc.onclick=ev=>{ev.stopPropagation();cardsOcultas.add(c[1]);
   try{localStorage.setItem('chase-cards-ocultas',JSON.stringify(Array.from(cardsOcultas)))}catch(e){}
   pintarCards();toast('Sugerencia oculta. La restauras en ⚙️ Ajustes.')};
  b.appendChild(oc);b.onclick=()=>send(c[3]);$('cardGrid').appendChild(b)})}
pintarCards();
document.querySelectorAll('[data-q]').forEach(b=>b.onclick=()=>send(b.dataset.q));
/* ---------- composer ---------- */
function cuenta(){const adj=adjuntos.reduce((n,a)=>n+dEstimateTokens(a.texto),0);
 $('cuenta').textContent=m.value.length.toLocaleString('es-CO')+' caracteres · ≈'+
 (dEstimateTokens(m.value)+adj).toLocaleString('es-CO')+' tokens de contexto'+
 (adj?' (adjuntos ≈'+adj.toLocaleString('es-CO')+')':'')+' · estimación local';
 guardarBorrador();
 m.style.height='auto';m.style.height=Math.min(190,m.scrollHeight)+'px'}
m.addEventListener('input',cuenta);
m.addEventListener('keydown',e=>{const enviar=prefs.enter
 ?(e.key==='Enter'&&!e.shiftKey):(e.key==='Enter'&&(e.ctrlKey||e.metaKey));
 if(enviar){e.preventDefault();ocultarSlash();send(m.value)}
 if(e.key==='Escape')ocultarSlash()});
$('enviar').onclick=()=>send(m.value);
$('btnLimpiar').onclick=()=>{m.value='';cuenta();m.focus()};
$('btnFuerte').onclick=()=>{fuerte=!fuerte;$('btnFuerte').classList.toggle('on',fuerte);
 toast(fuerte?'Modelo fuerte activado para tus mensajes.':'Modelo diario otra vez.')};
const SR=window.SpeechRecognition||window.webkitSpeechRecognition;
if(!SR){$('btnMic').disabled=true;$('btnMic').title='Este navegador no ofrece dictado por voz.';$('btnMic').style.opacity=.5}
else{let rec=null;
 $('btnMic').onclick=()=>{if(rec){rec.stop();return}
  rec=new SR();rec.lang='es-CO';rec.interimResults=false;
  rec.onresult=e=>{m.value+=(m.value?' ':'')+e.results[0][0].transcript;cuenta();m.focus()};
  rec.onend=()=>{rec=null;$('btnMic').classList.remove('rec');$('btnMic').textContent='🎙 Dictar'};
  rec.onerror=()=>{toast('No pude dictar: revisa el permiso del micrófono.')};
  rec.start();$('btnMic').classList.add('rec');$('btnMic').textContent='⏹ Detener'}}
/* ---------- header actions ---------- */
async function nuevoChat(){try{const c=await api('/api/chats/new',{method:'POST',body:JSON.stringify({})});
 chats[c.id]=c;await loadList();openChat(c.id);m.focus();toast('Chat paralelo nuevo, listo.')}
 catch(e){toast('No pude crear el chat: '+e)}}
$('nuevo').onclick=nuevoChat;$('btnNuevo').onclick=nuevoChat;
$('btnTools').onclick=()=>send('herramientas');
$('btnStatus').onclick=()=>send('status');
$('btnAyuda').onclick=()=>$('ayuda').showModal();
$('menuBtn').onclick=()=>$('side').classList.toggle('open');
/* ---------- conectores / MCP: ver, incluir, probar, activar ---------- */
let connEntries=[];
function connMsg(t){const el=$('connMsg');el.style.display=t?'block':'none';el.textContent=t||''}
function connBadge(t,cls){const b=document.createElement('span');b.className='badge'+(cls?' '+cls:'');b.textContent=t;return b}
function connBtn(label,title,fn){const b=document.createElement('button');b.className='cbtn';b.textContent=label;b.title=title||'';b.onclick=fn;return b}
async function connTest(e){connMsg('Probando «'+e.name+'» de verdad, sin ejecutar herramientas…');
 try{const j=await api('/api/connectors/test',{method:'POST',body:JSON.stringify({id:e.id})});connMsg(j.message)}
 catch(err){connMsg('⚠️ No pude probar: '+err)}}
function connUsar(e){show('chat');
 const pre=e.kind==='mcp'?('mcp '+e.id+' '):(e.kind==='cli'?('cli '+e.id+' '):'conectores');
 m.value=pre;cuenta();m.focus();
 toast(e.kind==='conector'?'Escribe «conectores» o pide lo que necesitas en lenguaje normal.':'Completa el mensaje y envía: Chase pide tu sí si la acción actúa.')}
function connEditar(e){$('connForm').classList.add('show');
 $('cfNombre').value=e.name||'';$('cfId').value=e.id||'';
 $('cfTipo').value=(e.transport==='mcp-http'||e.transport==='mcp-stdio'||e.transport==='cli')?e.transport:'api';
 $('cfUrl').value=e.url||'';$('cfCmd').value=e.command||'';
 $('cfArgs').value=(e.args||[]).join('\n');$('cfTokenEnv').value=e.token_env||'';
 $('cfTools').value=(e.tools||[]).join(', ');$('cfDesc').value=e.description||'';
 $('cfActivo').checked=!!e.enabled;$('cfMsg').textContent='';
 cfTipoUI();$('connForm').scrollIntoView({behavior:'smooth',block:'start'});$('cfNombre').focus()}
async function connToggle(e){const copy=Object.assign({},e);copy.enabled=!e.enabled;
 delete copy.status;delete copy.applies;delete copy.user;
 try{const j=await api('/api/connectors/save',{method:'POST',body:JSON.stringify(copy)});
  toast(j.message);abrirPanel()}catch(err){connMsg('⚠️ '+err)}}
async function connBorrar(e){if(!confirm('¿Borrar «'+e.name+'» de tus conectores guardados?'))return;
 try{const j=await api('/api/connectors/delete',{method:'POST',body:JSON.stringify({id:e.id})});
  toast(j.message);abrirPanel()}catch(err){connMsg('⚠️ '+err)}}
function pintarConectores(entries){
 const body=$('panelBody');body.textContent='';
 if(!entries.length){body.textContent='Sin resultados para esa búsqueda. Prueba: mcp, cli, correo, nube, git…';return}
 const grid=document.createElement('div');grid.className='conn-grid';
 entries.forEach(e=>{
  const card=document.createElement('div');card.className='conn-card';
  const h=document.createElement('h3');h.textContent=e.name;card.appendChild(h);
  const meta=document.createElement('div');meta.className='conn-meta';
  const ok=['activo','configurado','instalado','disponible'].includes(e.status);
  meta.appendChild(connBadge(e.status,ok?'ok':'warn'));
  meta.appendChild(connBadge(e.kind+' · '+e.transport));
  meta.appendChild(connBadge(e.id));
  if(e.user)meta.appendChild(connBadge('tuyo, guardado aquí','ok'));
  if(!e.applies)meta.appendChild(connBadge('no aplica aquí','warn'));
  card.appendChild(meta);
  const d=document.createElement('p');d.textContent=e.description||'';card.appendChild(d);
  if(e.setup&&!ok){const sp=document.createElement('p');sp.textContent='Configurar: '+e.setup;card.appendChild(sp)}
  const act=document.createElement('div');act.className='conn-actions';
  act.appendChild(connBtn('▶ Probar','Prueba real sin ejecutar herramientas',()=>connTest(e)));
  act.appendChild(connBtn('💬 Usar en el chat','Prepara el mensaje en el chat',()=>connUsar(e)));
  if(e.transport!=='builtin'&&e.transport!=='channel')
   act.appendChild(connBtn(e.user?'✏️ Editar':'＋ Incluir / activar','Incluirlo o editarlo con el formulario',()=>connEditar(e)));
  if(e.user||e.status==='plantilla apagada')
   act.appendChild(connBtn(e.enabled?'⏸ Apagar':'▶ Activar','Activar o apagar sin borrar',()=>connToggle(e)));
  if(e.user)act.appendChild(connBtn('🗑 Borrar','Borrar de tus conectores guardados',()=>connBorrar(e)));
  card.appendChild(act);grid.appendChild(card)});
 body.appendChild(grid)}
async function abrirPanel(){show('panel');$('titulo').textContent='🔌 Conectores, MCP y CLI';
 $('estado').textContent='Todo lo que Chase puede conectar en este equipo: prueba, incluye los tuyos, actívalos o apágalos desde aquí. Nada es obligatorio y listar cuesta 0 tokens.';
 $('panelBody').textContent='Cargando…';
 try{const f=$('panelFiltro').value.trim();
  const j=await api('/api/connectors'+(f?'?filter='+encodeURIComponent(f):''));
  connEntries=j.entries||[];pintarConectores(connEntries)}
 catch(e){$('panelBody').textContent='No pude cargar conectores: '+e}}
function cfTipoUI(){const t=$('cfTipo').value;
 $('cfUrlWrap').style.display=(t==='mcp-http'||t==='api')?'flex':'none';
 $('cfCmdWrap').style.display=(t==='mcp-stdio'||t==='cli')?'flex':'none';
 $('cfArgsWrap').style.display=(t==='mcp-stdio'||t==='cli')?'flex':'none'}
async function cfGuardarFn(){
 const t=$('cfTipo').value;
 const kind=t==='cli'?'cli':(t==='api'?'conector':'mcp');
 const entry={id:$('cfId').value.trim().toLowerCase(),name:$('cfNombre').value.trim(),
  kind:kind,transport:t,description:$('cfDesc').value.trim(),
  url:$('cfUrl').value.trim(),command:$('cfCmd').value.trim(),
  args:$('cfArgs').value.split('\n').map(x=>x.trim()).filter(x=>x),
  token_env:$('cfTokenEnv').value.trim(),
  tools:$('cfTools').value.split(',').map(x=>x.trim()).filter(x=>x),
  enabled:$('cfActivo').checked};
 $('cfMsg').textContent='Guardando…';
 try{const j=await api('/api/connectors/save',{method:'POST',body:JSON.stringify(entry)});
  $('cfMsg').textContent=j.message;connMsg(j.message);toast('Conector guardado en este computador.');
  $('panelFiltro').value='';abrirPanel()}
 catch(e){$('cfMsg').textContent='⚠️ '+e}}
$('btnConn').onclick=abrirPanel;$('panelAplicar').onclick=abrirPanel;
$('connTodos').onclick=()=>{$('panelFiltro').value='';abrirPanel()};
$('connSoloMcp').onclick=()=>{$('panelFiltro').value='mcp';abrirPanel()};
$('connSoloCli').onclick=()=>{$('panelFiltro').value='cli';abrirPanel()};
$('btnConnNuevo').onclick=()=>{const f=$('connForm');f.classList.toggle('show');
 if(f.classList.contains('show')){$('cfMsg').textContent='';cfTipoUI();$('cfNombre').focus()}};
$('cfTipo').addEventListener('change',cfTipoUI);
$('cfGuardar').onclick=cfGuardarFn;
$('cfCancelar').onclick=()=>$('connForm').classList.remove('show');
let connT;$('panelFiltro').addEventListener('input',()=>{clearTimeout(connT);connT=setTimeout(abrirPanel,220)});
$('panelFiltro').addEventListener('keydown',e=>{if(e.key==='Enter')abrirPanel()});
$('panelVolver').onclick=()=>show('chat');
/* theme + font size, remembered on this computer */
let temaModo='oscuro';try{temaModo=localStorage.getItem('chase-tema')||'oscuro'}catch(e){}
const mqTema=window.matchMedia('(prefers-color-scheme: light)');
function tema(modo){temaModo=modo;const light=modo==='claro'||(modo==='sistema'&&mqTema.matches);
 document.body.classList.toggle('light',light);
 $('btnTema').textContent=modo==='sistema'?'🖥':(light?'☀️':'🌙');
 $('btnTema').title='Tema: '+modo+' (clic para rotar claro/oscuro/sistema)';
 try{localStorage.setItem('chase-tema',modo)}catch(e){}}
mqTema.addEventListener&&mqTema.addEventListener('change',()=>{if(temaModo==='sistema')tema('sistema')});
$('btnTema').onclick=()=>tema(temaModo==='oscuro'?'claro':temaModo==='claro'?'sistema':'oscuro');
tema(['claro','oscuro','sistema'].includes(temaModo)?temaModo:'oscuro');
let fs=16;try{fs=parseInt(localStorage.getItem('chase-fs')||'16',10)||16}catch(e){}
function aplicarFs(){fs=Math.max(13,Math.min(22,fs));
 document.documentElement.style.setProperty('--fs',fs+'px');
 try{localStorage.setItem('chase-fs',String(fs))}catch(e){}}
$('btnMas').onclick=()=>{fs++;aplicarFs()};$('btnMenos').onclick=()=>{fs--;aplicarFs()};aplicarFs();
/* search + shortcuts + health */
let bt;$('buscar').addEventListener('input',()=>{clearTimeout(bt);bt=setTimeout(loadList,180)});
document.addEventListener('keydown',e=>{
 if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==='k'){e.preventDefault();abrirPaleta()}
 if(e.altKey&&e.key.toLowerCase()==='o'){e.preventDefault();abrirNotas()}
 if(e.altKey&&e.key.toLowerCase()==='p'){e.preventDefault();togglePanel()}
 if(e.altKey&&e.key.toLowerCase()==='n'){e.preventDefault();nuevoChat()}
 if(e.altKey&&e.key.toLowerCase()==='g'){e.preventDefault();abrirGrafo()}});
async function salud(){try{const r=await fetch('/api/health');const j=await r.json();
  $('salud').classList.remove('off');$('saludTxt').textContent='Chase '+(j.version||'')+' · local OK'}
 catch(e){$('salud').classList.add('off');$('saludTxt').textContent='sin conexión local'}}
salud();setInterval(salud,20000);
async function cargarModelo(conModelos){try{const j=await api('/api/modelo'+(conModelos?'?modelos=1':''));const e=j.estado;
$('modeloActivo').textContent='Activo: '+e.provider+' · diario '+e.model_daily+(e.model_strong?' · fuerte '+e.model_strong:'')+(e.last_fallback?' · '+e.last_fallback:'');
const sp=$('selProveedor');sp.innerHTML='';for(const o of e.options){const op=document.createElement('option');op.value=o.id;
op.textContent=o.name+(o.current?' (activo)':o.configured?' (listo)':o.local?' (local)':' (falta '+o.key_env+')');op.selected=o.current;sp.appendChild(op)}
if(j.modelos){const sm=$('selModelo');sm.innerHTML='';for(const id of j.modelos){const op=document.createElement('option');op.value=id;op.textContent=id;op.selected=id===e.model_daily;sm.appendChild(op)}}
if(j.modelos_error)$('modeloMsg').textContent='No pude listar modelos de la API activa: '+j.modelos_error+' Puedes cambiar de proveedor arriba.';
}catch(err){$('modeloActivo').textContent='No pude leer el estado del proveedor: '+err.message}}
$('btnCambiarProveedor').onclick=async()=>{$('modeloMsg').textContent='Cambiando proveedor…';try{const j=await api('/api/modelo/proveedor',{method:'POST',body:JSON.stringify({id:$('selProveedor').value})});
$('modeloMsg').textContent=j.mensaje;await cargarModelo(true)}catch(err){$('modeloMsg').textContent=err.message}};
$('btnCambiarModelo').onclick=async()=>{const id=$('selModelo').value;if(!id){$('modeloMsg').textContent='Primero carga la lista de modelos con Probar conexión.';return}
try{const j=await api('/api/modelo/modelo',{method:'POST',body:JSON.stringify({id:id})});$('modeloMsg').textContent=j.mensaje;await cargarModelo(false)}catch(err){$('modeloMsg').textContent=err.message}};
$('btnProbarApi').onclick=async()=>{$('modeloMsg').textContent='Probando conexión (0 tokens)…';try{const j=await api('/api/modelo/probar',{method:'POST',body:'{}'});
$('modeloMsg').textContent=j.mensaje;await cargarModelo(true)}catch(err){$('modeloMsg').textContent=err.message}};
cargarModelo(true);

/* ---------- graph (own canvas, no libraries) ---------- */
let grafoData=null,grafoNodes=[],grafoSel=null,grafoScale=1,grafoOX=0,grafoOY=0,grafoDrag=null,grafoPan=null;
const gc=$('grafoCanvas'),gx=gc.getContext('2d');
async function abrirGrafo(){show('grafo');$('titulo').textContent='🕸 Grafo de interconexiones';
 $('estado').textContent='Notas, enlaces y etiquetas de tu cerebro, local y a 0 tokens. Arrastra nodos, rueda para zoom, toca un nodo para ver vecinos.';
 if(!grafoData)await cargarGrafo();else prepararGrafo()}
async function cargarGrafo(){$('grafoInfo').textContent='Cargando grafo local (0 tokens)…';
 try{grafoData=await api('/api/graph');prepararGrafo()}
 catch(e){$('grafoInfo').textContent='No pude cargar el grafo: '+e}}
function prepararGrafo(){const r=gc.getBoundingClientRect();
 gc.width=Math.max(300,r.width)*devicePixelRatio;gc.height=Math.max(300,r.height)*devicePixelRatio;
 const W=gc.width/devicePixelRatio,H=gc.height/devicePixelRatio;
 grafoNodes=grafoData.nodes.map((n,i)=>{const a=i*2.399963,rad=40+22*Math.sqrt(i);
  return Object.assign({},n,{x:W/2+rad*Math.cos(a),y:H/2+rad*Math.sin(a),vx:0,vy:0})});
 const by={};grafoNodes.forEach(n=>by[n.id]=n);grafoData._by=by;
 for(let it=0;it<140;it++){
  for(const a of grafoNodes){a.vx*=0.82;a.vy*=0.82;
   for(const b of grafoNodes){if(a===b)continue;let dx=a.x-b.x,dy=a.y-b.y,d2=dx*dx+dy*dy+40;
    a.vx+=dx/d2*260;a.vy+=dy/d2*260}
   a.vx+=(W/2-a.x)*0.002;a.vy+=(H/2-a.y)*0.002}
  for(const e of grafoData.edges){const a=by[e.from],b=by[e.to];if(!a||!b)continue;
   let dx=b.x-a.x,dy=b.y-a.y,d=Math.hypot(dx,dy)||1,f=(d-110)*0.012;
   a.vx+=dx/d*f;a.vy+=dy/d*f;b.vx-=dx/d*f;b.vy-=dy/d*f}
  for(const a of grafoNodes){a.x+=a.vx;a.y+=a.vy}}
 const st=grafoData.stats;
 $('grafoInfo').textContent=st.notes+' notas · '+st.tags+' etiquetas · '+st.missing+' enlaces faltantes · '+
  st.edges+' conexiones · '+st.orphans+' huérfanas · '+st.components+' componentes'+
  (st.hubs&&st.hubs.length?'\nCentros (hubs): '+st.hubs.join(', '):'');
 dibujarGrafo()}
function visibleGrafo(n){const q=$('grafoBuscar').value.toLowerCase(),f=$('grafoFiltro').value;
 if(f==='huerfana'&&!n.orphan)return false;if(f&&f!=='huerfana'&&n.kind!==f)return false;
 return !q||(n.label+' '+(n.path||'')).toLowerCase().includes(q)}
function dibujarGrafo(){if(!grafoData)return;
 const W=gc.width/devicePixelRatio,H=gc.height/devicePixelRatio;
 const light=document.body.classList.contains('light');
 gx.setTransform(devicePixelRatio,0,0,devicePixelRatio,0,0);gx.clearRect(0,0,W,H);
 gx.translate(grafoOX,grafoOY);gx.scale(grafoScale,grafoScale);
 const by=grafoData._by;
 gx.strokeStyle=light?'rgba(46,139,71,.4)':'rgba(126,224,143,.35)';gx.lineWidth=1/grafoScale;
 for(const e of grafoData.edges){const a=by[e.from],b=by[e.to];
  if(!a||!b||!visibleGrafo(a)||!visibleGrafo(b))continue;
  gx.beginPath();gx.moveTo(a.x,a.y);gx.lineTo(b.x,b.y);gx.stroke()}
 for(const n of grafoNodes){if(!visibleGrafo(n))continue;
  const r=5+Math.min(14,n.degree*1.6);
  gx.fillStyle=n===grafoSel?'#ffd54f':n.kind==='etiqueta'?'#64b5f6':n.kind==='faltante'?'#e57373':n.orphan?'#9e9e9e':'#57b96e';
  gx.beginPath();gx.arc(n.x,n.y,r,0,7);gx.fill();
  gx.fillStyle=light?'#16211a':'#eef3ee';gx.font=(12/grafoScale+3)+'px system-ui';
  gx.fillText(n.label.slice(0,34),n.x+r+3,n.y+4)}}
function nodoEn(ev){const r=gc.getBoundingClientRect();
 const x=(ev.clientX-r.left-grafoOX)/grafoScale,y=(ev.clientY-r.top-grafoOY)/grafoScale;
 let best=null,bd=1e9;for(const n of grafoNodes){if(!visibleGrafo(n))continue;
  const d=Math.hypot(n.x-x,n.y-y);if(d<bd){bd=d;best=n}}return bd<26?best:null}
gc.addEventListener('pointerdown',ev=>{gc.setPointerCapture(ev.pointerId);const n=nodoEn(ev);
 if(n){grafoDrag=n;grafoSel=n;infoNodo(n)}else grafoPan={x:ev.clientX-grafoOX,y:ev.clientY-grafoOY};dibujarGrafo()});
gc.addEventListener('pointermove',ev=>{const r=gc.getBoundingClientRect();
 if(grafoDrag){grafoDrag.x=(ev.clientX-r.left-grafoOX)/grafoScale;
  grafoDrag.y=(ev.clientY-r.top-grafoOY)/grafoScale;dibujarGrafo()}
 else if(grafoPan){grafoOX=ev.clientX-grafoPan.x;grafoOY=ev.clientY-grafoPan.y;dibujarGrafo()}});
gc.addEventListener('pointerup',()=>{grafoDrag=null;grafoPan=null});
gc.addEventListener('wheel',ev=>{ev.preventDefault();
 grafoScale=Math.max(.25,Math.min(4,grafoScale*(ev.deltaY<0?1.12:.89)));dibujarGrafo()},{passive:false});
function infoNodo(n){const vec=new Set();
 grafoData.edges.forEach(e=>{if(e.from===n.id)vec.add(grafoData._by[e.to].label);
  if(e.to===n.id)vec.add(grafoData._by[e.from].label)});
 $('grafoInfo').textContent=n.label+' ('+n.kind+')'+(n.path?'\n'+n.path:'')+
  '\n'+n.degree+' conexiones'+(vec.size?'\nVecinos: '+Array.from(vec).join(', '):'\nHuérfana: sin conexiones todavía.')}
$('btnGrafo').onclick=abrirGrafo;
$('grafoVolver').onclick=()=>show('chat');
$('grafoRecargar').onclick=cargarGrafo;
$('grafoCentrar').onclick=()=>{grafoScale=1;grafoOX=0;grafoOY=0;dibujarGrafo()};
$('grafoZoomMas').onclick=()=>{grafoScale=Math.min(4,grafoScale*1.2);dibujarGrafo()};
$('grafoZoomMenos').onclick=()=>{grafoScale=Math.max(.25,grafoScale/1.2);dibujarGrafo()};
$('grafoBuscar').addEventListener('input',dibujarGrafo);
$('grafoFiltro').addEventListener('change',dibujarGrafo);
window.addEventListener('resize',()=>{if(view==='grafo'&&grafoData)prepararGrafo()});
/* ---------- estado vivo: dashboard + inspector ---------- */
let statusCache=null;
function fmtN(n){return (n||0).toLocaleString('es-CO')}
function statHTML(b,span){return '<div class="stat"><b>'+esc(String(b))+'</b><span>'+esc(span)+'</span></div>'}
function kv(k,v){return '<div class="kv"><span>'+esc(k)+'</span><b>'+esc(String(v==null||v===''?'—':v))+'</b></div>'}
async function cargarStatus(){try{statusCache=await api('/api/status')}catch(e){return}
 const st=statusCache;
 $('dash').innerHTML=
  statHTML(fmtN(st.notes),'📓 notas en tu cerebro')+
  statHTML(fmtN(st.tokens_today),'🎟 tokens de modelo hoy')+
  statHTML(fmtN(st.parallel_chats+1),'💬 chats de trabajo')+
  statHTML(st.model_ready?'Listo':'Sin clave','🧠 '+(st.model_daily||st.provider||'modelo'))+
  statHTML('0 tokens','⚡ lo frecuente, local');
 $('inspStats').innerHTML=
  statHTML(fmtN(st.notes),'notas')+statHTML(fmtN(st.paragraphs),'párrafos indexados')+
  statHTML(fmtN(st.skills),'habilidades')+statHTML(fmtN(st.turns),'turnos guardados');
 const pct=st.daily_limit?Math.min(100,Math.round(100*st.tokens_today/st.daily_limit)):0;
 $('inspBar').style.width=pct+'%';
 $('inspTok').textContent=fmtN(st.tokens_today)+' / '+fmtN(st.daily_limit)+' ('+pct+'%)';
 $('inspModelo').innerHTML=
  kv('Proveedor',st.provider)+kv('Diario',st.model_daily)+kv('Fuerte',st.model_strong)+
  kv('Clave configurada',st.model_ready?'sí (nunca se muestra)':'no')+
  kv('Último usado',st.last_used);
 $('inspCerebro').innerHTML=
  kv('Carpeta cerebro',st.cerebro)+kv('Chats',st.chats)+
  kv('Paralelos',st.parallel_chats)+kv('Canales',st.channels)+
  kv('Versión','Chase '+st.version)+kv('Plataforma',st.platform)+
  kv('Desktop abierto hace',Math.floor(st.uptime_seconds/60)+' min')}
function togglePanel(){const el=$('inspector');el.classList.toggle('show');
 $('btnPanel').classList.toggle('on',el.classList.contains('show'));
 if(el.classList.contains('show'))cargarStatus()}
$('btnPanel').onclick=togglePanel;
$('inspRefrescar').onclick=()=>{cargarStatus();toast('Panel actualizado con el estado real.')};
$('inspNotas').onclick=()=>abrirNotas();
$('inspGrafo').onclick=()=>abrirGrafo();
/* ---------- exportar chat ---------- */
$('btnExportar').onclick=async()=>{try{
 const r=await fetch('/api/export?id='+encodeURIComponent(active),{headers:{'X-Chase-Token':TOKEN}});
 if(!r.ok)throw new Error(await r.text());
 const blob=await r.blob();const a=document.createElement('a');
 a.href=URL.createObjectURL(blob);
 a.download='chase-'+(chats[active]?chats[active].title:'chat').replace(/[^\wáéíóúñ -]/gi,'')+'.md';
 a.click();setTimeout(()=>URL.revokeObjectURL(a.href),4000);
 toast('Chat descargado en Markdown.')}catch(e){toast('No pude exportar: '+e)}};
/* ---------- notas del cerebro ---------- */
let notaActual=null;
async function abrirNotas(){show('notas');$('titulo').textContent='📓 Mis notas';
 $('estado').textContent='Explorador local de tu carpeta cerebro: leer aquí cuesta 0 tokens. '+
 'Pregúntale a Chase sobre una nota solo cuando quieras análisis.';
 await cargarNotas()}
async function cargarNotas(){const q=$('notasBuscar').value.trim();
 $('notasLista').innerHTML='<p class="sub">Cargando notas…</p>';
 try{const j=await api('/api/notes'+(q?'?q='+encodeURIComponent(q):''));
  $('notasLista').innerHTML='';
  if(!j.notes.length){$('notasLista').innerHTML='<p class="sub">Sin notas que coincidan en «'+
   esc(j.cerebro||'cerebro')+'».</p>';return}
  j.notes.forEach(n=>{const b=document.createElement('button');b.className='nota';
   if(notaActual&&notaActual.path===n.path)b.classList.add('sel');
   b.innerHTML='<b>'+esc(n.title)+'</b><span>'+esc(n.path)+' · '+
    Math.max(1,Math.round(n.size/102.4)/10)+' KB · '+
    new Date(n.updated).toLocaleDateString('es-CO')+'</span>';
   b.onclick=()=>leerNota(n.path);$('notasLista').appendChild(b)})}
 catch(e){$('notasLista').innerHTML='<p class="sub">No pude listar notas: '+esc(String(e))+'</p>'}}
async function leerNota(path){try{const j=await api('/api/notes/read?path='+encodeURIComponent(path));
  notaActual=j;
  $('notaLector').innerHTML='<div class="msg chase">'+md(j.content)+'</div>'+
   (j.truncated?'<p style="color:var(--warn)">Nota larga: muestro los primeros 256 KB.</p>':'');
  document.querySelectorAll('.nota').forEach(el=>el.classList.toggle('sel',
   el.textContent.includes(path)))}
 catch(e){toast('No pude leer la nota: '+e)}}
$('btnNotas').onclick=abrirNotas;
$('notasVolver').onclick=()=>show('chat');
$('notasRecargar').onclick=cargarNotas;
let nt;$('notasBuscar').addEventListener('input',()=>{clearTimeout(nt);nt=setTimeout(cargarNotas,200)});
$('notaCopiar').onclick=()=>{if(!notaActual){toast('Elige primero una nota.');return}
 navigator.clipboard&&navigator.clipboard.writeText(notaActual.content).then(()=>toast('Nota copiada.'))};
$('notaPreguntar').onclick=()=>{if(!notaActual){toast('Elige primero una nota.');return}
 show('chat');m.value='Sobre mi nota «'+notaActual.title+'» ('+notaActual.path+
 '): resume lo importante, dime qué falta y qué debería hacer después.';
 cuenta();m.focus()};
/* ---------- adjuntos de texto + arrastrar y soltar ---------- */
function pintarChips(){const c=$('chips');c.innerHTML='';
 c.classList.toggle('show',adjuntos.length>0);
 adjuntos.forEach((a,i)=>{const d=document.createElement('span');d.className='chip';
  d.innerHTML='📎 '+esc(a.nombre)+' ('+Math.max(1,Math.round(a.texto.length/102.4)/10)+' KB) '+
   '<span class="dest">'+esc(dDestino(a.nombre))+'</span>';
  const pv=document.createElement('button');pv.textContent='👁';pv.title='Vista previa sin salir del chat';
  pv.onclick=()=>mostrarArtefactoTexto('Vista previa · '+a.nombre,a.texto.slice(0,20000));
  const x=document.createElement('button');x.textContent='✕';x.title='Quitar adjunto';
  x.onclick=()=>{adjuntos.splice(i,1);pintarChips();cuenta()};
  d.appendChild(pv);d.appendChild(x);c.appendChild(d)});cuenta()}
async function adjuntarArchivos(files){let ok=0;
 for(const f of files){if(f.size>2*1024*1024){toast('«'+f.name+'» pasa de 2 MB: no lo adjunto.');continue}
  try{const texto=await f.text();
   if(texto.includes('\u0000')){toast('«'+f.name+'» no es texto legible.');continue}
   const nuevo={nombre:f.name,texto:texto.slice(0,300000)};
   if(dDedupeAdjuntos(adjuntos,nuevo)){toast('«'+f.name+'» ya está adjunto: no lo duplico.');continue}
   adjuntos.push(nuevo);ok++}
  catch(e){toast('No pude leer «'+f.name+'».')}}
 pintarChips();if(ok){toast(ok+' archivo(s) adjunto(s). Escribe qué quieres que haga con eso.');m.focus()}}
$('btnAdjuntar').onclick=()=>$('archivo').click();
$('archivo').addEventListener('change',e=>{adjuntarArchivos(e.target.files);e.target.value=''});
let dragN=0;
window.addEventListener('dragenter',e=>{e.preventDefault();dragN++;$('drop').classList.add('show')});
window.addEventListener('dragleave',e=>{dragN--;if(dragN<=0)$('drop').classList.remove('show')});
window.addEventListener('dragover',e=>e.preventDefault());
window.addEventListener('drop',e=>{e.preventDefault();dragN=0;$('drop').classList.remove('show');
 if(e.dataTransfer&&e.dataTransfer.files.length)adjuntarArchivos(e.dataTransfer.files)});
/* ---------- plantillas / menú slash ---------- */
const PLANTILLAS=[
 ['📋 Resumir','Resume esto en viñetas claras y dime la acción siguiente:\n'],
 ['🌱 Campo','Con mis datos de campo: dime estado, pendientes y próximos pasos.'],
 ['📊 Datos','Analiza estos datos a 0 tokens si puedes: totales, promedio y qué se sale de lo normal:\n'],
 ['✍️ Redactar','Redacta un mensaje corto, claro y amable sobre: '],
 ['🔎 Investigar','Investiga con fuentes citadas y separa hecho de opinión: '],
 ['🧪 Revisar','Revisa esto buscando errores, vacíos y contradicciones, con evidencia:\n'],
 ['📅 Plan','Hazme un plan por pasos, con riesgos y cómo verificar cada paso, para: '],
 ['☕ Café','En unidades cafeteras colombianas, calcula y explica: ']];
function mostrarSlash(filtro){const el=$('slash');el.innerHTML='';
 const f=(filtro||'').toLowerCase();
 PLANTILLAS.concat(plantillasPersonales().map(p=>['⭐ '+p.nombre,p.texto]))
  .filter(p=>!f||p[0].toLowerCase().includes(f)).forEach(p=>{
  const b=document.createElement('button');b.setAttribute('role','option');
  b.innerHTML='<b>'+esc(p[0])+'</b><small>'+esc(p[1].trim().slice(0,90))+'…</small>';
  b.onclick=()=>{let txt=p[1];const vals={};
   for(const v of dTemplateVars(txt)){const r=prompt('Valor para {{'+v+'}}:','');if(r===null)return;vals[v]=r}
   m.value=dFillTemplate(txt,vals);ocultarSlash();cuenta();m.focus()};el.appendChild(b)});
 el.classList.toggle('show',el.children.length>0)}
function ocultarSlash(){$('slash').classList.remove('show')}
$('btnPlantillas').onclick=()=>{$('slash').classList.contains('show')?ocultarSlash():mostrarSlash('')};
m.addEventListener('input',()=>{const v=m.value;
 if(v.startsWith('/')&&!v.includes('\n'))mostrarSlash(v.slice(1));else ocultarSlash()});
/* ---------- paleta de comandos ---------- */
let paletaSel=0,paletaItems=[];let pintarPaletaSinNotas=null;
function comandos(){const base=[
 ['＋','Nuevo chat paralelo','Alt+N',()=>nuevoChat()],
 ['📓','Mis notas del cerebro','Alt+O',()=>abrirNotas()],
 ['🕸','Grafo de interconexiones','Alt+G',()=>abrirGrafo()],
 ['📌','Panel de estado vivo','Alt+P',()=>togglePanel()],
 ['🧰','Herramientas locales (0 tokens)','',()=>send('herramientas')],
 ['📊','Status y saldo','',()=>send('status')],
 ['🔌','Conectores / MCP / CLI','',()=>abrirPanel()],
 ['🌱','Trabajo de campo','',()=>send('estado de campo')],
 ['📈','Trading opcional (paper)','',()=>send('estado trading')],
 ['📊','Gráfico de barras de ejemplo','',()=>send('grafica de barras: Café=120, Plátano=80, Maíz=45')],
 ['⬇','Exportar este chat (Markdown)','',()=>$('btnExportar').click()],
 ['📎','Adjuntar archivo de texto','',()=>$('archivo').click()],
 ['⚙️','Ajustes de la interfaz','',()=>$('ajustes').showModal()],
  ['⬇','Exportar este chat (HTML fiel)','',()=>exportarHTML()],
  ['🗂','Espacios de trabajo guardados','',()=>abrirEspacios()],
  ['🗑','Papelera de chats','',()=>abrirPapelera()],
  ['⭐','Nueva plantilla personal (con {{variables}})','',()=>nuevaPlantilla()],
  ['⭐','Exportar mis plantillas (JSON)','',()=>exportarPlantillas()],
  ['📌','Instrucción permanente de este chat','',()=>editarInstruccion()],
  ['❓','Ayuda y atajos (imprimible)','',()=>$('ayuda').showModal()]];
 Object.values(chats).forEach(c=>base.push(['💬','Ir al chat: '+c.title,c.kind,
  ()=>{show('chat');openChat(c.id)}]));
 return base}
let paletaNotas=[],paletaUltimaQ='';
function pintarPaleta(){const q=$('paletaInput').value.trim().toLowerCase();
 paletaItems=comandos().filter(c=>!q||(c[1]+' '+c[2]).toLowerCase().includes(q))
  .concat(paletaNotas);
 if(q.length>=2&&q!==paletaUltimaQ){paletaUltimaQ=q;api('/api/notes?q='+encodeURIComponent(q)).then(j=>{
  paletaNotas=(j.notes||[]).slice(0,8).map(n=>['📓','Nota: '+n.title,n.path,
   ()=>{abrirNotas().then(()=>leerNota(n.path))}]);
  if($('paleta').open&&$('paletaInput').value.trim().toLowerCase()===q){
   const sel=paletaSel;pintarPaletaSinNotas();paletaSel=sel}}).catch(()=>{})}
 paletaSel=Math.min(paletaSel,Math.max(0,paletaItems.length-1));
 const el=$('paletaLista');el.innerHTML='';
 paletaItems.forEach((c,i)=>{const b=document.createElement('button');
  if(i===paletaSel)b.classList.add('sel');
  b.innerHTML='<span>'+c[0]+'</span><span>'+esc(c[1])+'</span><small>'+esc(c[2])+'</small>';
  b.onclick=()=>{$('paleta').close();c[3]()};el.appendChild(b)});
 if(!paletaItems.length)el.innerHTML='<p style="color:var(--mut)">Sin comandos para eso.</p>'}
function abrirPaleta(){$('paleta').showModal();$('paletaInput').value='';paletaSel=0;
 pintarPaleta();$('paletaInput').focus()}
$('btnPaleta').onclick=abrirPaleta;
$('paletaInput').addEventListener('input',()=>{paletaSel=0;pintarPaleta()});
$('paletaInput').addEventListener('keydown',e=>{
 if(e.key==='ArrowDown'){e.preventDefault();paletaSel=Math.min(paletaItems.length-1,paletaSel+1);pintarPaleta()}
 else if(e.key==='ArrowUp'){e.preventDefault();paletaSel=Math.max(0,paletaSel-1);pintarPaleta()}
 else if(e.key==='Enter'&&paletaItems[paletaSel]){e.preventDefault();
  const c=paletaItems[paletaSel];$('paleta').close();c[3]()}});
/* ---------- ajustes ---------- */
const ACENTOS=['#57b96e','#2e8b47','#e6a817','#4aa3df','#b07fe8','#e86a92','#20b2aa'];
function aplicarAcento(c){document.documentElement.style.setProperty('--acc',c);
 try{localStorage.setItem('chase-acento',c)}catch(e){}
 document.querySelectorAll('.sw').forEach(el=>el.classList.toggle('sel',el.dataset.c===c))}
ACENTOS.forEach(c=>{const b=document.createElement('button');b.className='sw';b.dataset.c=c;
 b.style.background=c;b.title='Acento '+c;b.onclick=()=>aplicarAcento(c);
 $('swatches').appendChild(b)});
try{const ac=localStorage.getItem('chase-acento');if(ac)aplicarAcento(ac)}catch(e){}
function aplicarPrefs(){document.body.classList.toggle('compact',!!prefs.compacto);
 $('setCompacto').checked=!!prefs.compacto;$('setEnter').checked=!!prefs.enter;
 $('setCards').checked=!!prefs.cards;$('setFs').textContent=fs;
 $('cards').style.display=prefs.cards?'block':'none';
 $('dash').classList.toggle('show',!!prefs.cards&&view==='chat');guardarPrefs()}
$('btnAjustes').onclick=()=>{aplicarPrefs();$('ajustes').showModal()};
$('setClaro').onclick=()=>tema('claro');$('setOscuro').onclick=()=>tema('oscuro');
$('setSistema').onclick=()=>tema('sistema');
$('setCompacto').onchange=e=>{prefs.compacto=e.target.checked;aplicarPrefs()};
$('setEnter').onchange=e=>{prefs.enter=e.target.checked;aplicarPrefs();
 toast(prefs.enter?'Enter envía.':'Ahora envías con Ctrl+Enter.')};
$('setCards').onchange=e=>{prefs.cards=e.target.checked;aplicarPrefs()};
$('setMas').onclick=()=>{fs++;aplicarFs();$('setFs').textContent=fs};
$('setMenos').onclick=()=>{fs--;aplicarFs();$('setFs').textContent=fs};
aplicarPrefs();cargarStatus();setInterval(cargarStatus,30000);


/* ===== D1-D50 tramo aplicado: estado, artefactos, espacios, papelera ===== */
function lsGet(k,def){try{const v=localStorage.getItem(k);return v?JSON.parse(v):def}catch(e){return def}}
function lsSet(k,v){try{localStorage.setItem(k,JSON.stringify(v))}catch(e){}}
function descargarTexto(nombre,texto,tipo){const a=document.createElement('a');
 a.href=URL.createObjectURL(new Blob([texto],{type:tipo||'text/plain;charset=utf-8'}));
 a.download=nombre;a.click();setTimeout(()=>URL.revokeObjectURL(a.href),4000)}
/* D1/D44: estado de ventana + borrador por chat + retomar */
let borradores=lsGet('chase-borradores',{});
function guardarBorrador(){if(m.value.trim())borradores[active]=m.value;else delete borradores[active];
 lsSet('chase-borradores',borradores);
 lsSet('chase-estado-ventana',{chat:active,view:view,
  inspector:$('inspector').classList.contains('show'),
  anchoInspector:$('inspector').style.width||'',cuando:Date.now()})}
function borrarBorrador(id){delete borradores[id];lsSet('chase-borradores',borradores)}
const _openChat=openChat;
openChat=async function(id){await _openChat(id);
 if(borradores[id]&&!m.value){m.value=borradores[id];cuenta();
  toast('Retomas donde ibas: borrador restaurado en este chat.')}
 guardarBorrador()};
const _show=show;show=function(v){_show(v);guardarBorrador()};
const _togglePanel=togglePanel;
togglePanel=function(){_togglePanel();guardarBorrador();
 if($('inspector').classList.contains('show'))cargarMemoria()};
$('btnPanel').onclick=togglePanel;
/* D2: inspector redimensionable (artefactos a la derecha) */
(function(){const h=$('inspResize');let drag=false;
 h.addEventListener('pointerdown',e=>{drag=true;h.setPointerCapture(e.pointerId)});
 h.addEventListener('pointermove',e=>{if(!drag)return;
  const w=Math.max(240,Math.min(640,window.innerWidth-e.clientX));
  $('inspector').style.width=w+'px';$('inspector').style.flex='0 0 '+w+'px'});
 h.addEventListener('pointerup',()=>{drag=false;guardarBorrador()})})();
/* D7: estado de red honesto */
function estadoRed(){const off=!navigator.onLine;
 $('salud').classList.toggle('off',off);
 if(off)$('saludTxt').textContent='sin red · lo local sigue a 0 tokens';else salud()}
window.addEventListener('offline',estadoRed);window.addEventListener('online',estadoRed);
/* D13: ramificar */
async function ramificar(texto){try{
 const c=await api('/api/chats/new',{method:'POST',
  body:JSON.stringify({title:'Rama · '+(chats[active]?chats[active].title:'chat')})});
 chats[c.id]=c;await loadList();await openChat(c.id);
 m.value=dBranchPrompt(chats[active]?chats[active].title:'chat',texto);
 cuenta();m.focus();toast('Rama creada: el hilo original queda intacto.')}
 catch(e){toast('No pude ramificar: '+e)}}
/* D15/D16/D28: artefacto tabla viva + gráfico honesto + vista previa */
let artTab=null,artAsc=true;
function mostrarArtefactoTexto(titulo,texto){artTab=null;
 $('inspector').classList.add('show');$('artefacto').classList.add('show');
 $('artTitulo').textContent=titulo;
 $('artBody').innerHTML='<pre style="white-space:pre-wrap;max-height:50vh;overflow:auto">'+esc(texto)+'</pre>'}
function abrirArtefacto(tab){artTab=tab;$('inspector').classList.add('show');
 $('artefacto').classList.add('show');pintarArtefacto()}
function pintarArtefacto(){if(!artTab)return;
 $('artTitulo').textContent='🧮 Tabla viva (clic en encabezado ordena · celdas editables)';
 const tot=dTotals(artTab);
 let h='<table><thead><tr>'+artTab.head.map((c,i)=>'<th data-col="'+i+'">'+esc(c)+' ↕</th>').join('')+'</tr></thead><tbody>';
 artTab.rows.forEach((r,ri)=>{h+='<tr>'+r.map((c,ci)=>
  '<td contenteditable="true" data-r="'+ri+'" data-c="'+ci+'">'+esc(c)+'</td>').join('')+'</tr>'});
 h+='<tr class="tot">'+tot.map(v=>'<td>'+(v==null?'':v)+'</td>').join('')+'</tr></tbody></table>';
 const valCol=tot.findIndex(v=>v!=null);
 if(valCol>0)h+='<p class="sub">Gráfico honesto (eje desde 0) + tabla adjunta arriba:</p>'+
  dChartSVG(artTab,0,valCol);
 $('artBody').innerHTML=h;
 $('artBody').querySelectorAll('th').forEach(th=>th.onclick=()=>{
  artAsc=!artAsc;artTab=dSortRows(artTab,+th.dataset.col,artAsc);pintarArtefacto()});
 $('artBody').querySelectorAll('td[contenteditable]').forEach(td=>{
  td.onblur=()=>{artTab.rows[+td.dataset.r][+td.dataset.c]=td.textContent.trim();
   pintarArtefacto();toast('Total recalculado localmente, 0 tokens.')}})}
$('artCerrar').onclick=()=>$('artefacto').classList.remove('show');
$('artCsv').onclick=()=>{if(!artTab){toast('Abre primero una tabla viva.');return}
 descargarTexto('chase-tabla.csv',dCSV(artTab),'text/csv;charset=utf-8')};
$('artSvg').onclick=()=>{if(!artTab){toast('Abre primero una tabla viva.');return}
 const tot=dTotals(artTab),vc=tot.findIndex(v=>v!=null);
 if(vc<=0){toast('La tabla no tiene columna numérica para graficar.');return}
 descargarTexto('chase-grafico.svg',dChartSVG(artTab,0,vc),'image/svg+xml')};
/* D19: exportación HTML fiel además del Markdown del servidor */
async function exportarHTML(){try{
 const full=await api('/api/chats?id='+encodeURIComponent(active));
 const turns=[];if(full.summary)turns.push({who:'Resumen',text:full.summary});
 (full.turns||[]).forEach(t=>{turns.push({who:'Tú',text:t.user});
  turns.push({who:'Chase'+(t.route?' · ruta '+t.route:''),text:t.assistant})});
 descargarTexto('chase-chat.html',
  dExportHTML(chats[active]?chats[active].title:'Chat',turns),'text/html;charset=utf-8');
 toast('Chat descargado en HTML fiel (cifras intactas).')}
 catch(e){toast('No pude exportar: '+e)}}
/* D25: papelera local 30 días */
function guardarEnPapelera(x){const p=dPurgeTrash(lsGet('chase-papelera',[]),Date.now(),30);
 p.unshift(x);lsSet('chase-papelera',p.slice(0,50))}
async function abrirPapelera(){let p=dPurgeTrash(lsGet('chase-papelera',[]),Date.now(),30);
 lsSet('chase-papelera',p);
 if(!p.length){toast('Papelera vacía. Los chats borrados viven aquí 30 días.');return}
 const lista=p.map((x,i)=>(i+1)+'. '+x.titulo+' ('+(x.turns||[]).length+' turnos, '+
  new Date(x.borrado).toLocaleDateString('es-CO')+')').join('\n');
 const r=prompt('Papelera (30 días). Escribe el número a restaurar, o «borrar N» para definitivo:\n'+lista,'1');
 if(!r)return;
 const del=r.trim().match(/^borrar\s+(\d+)$/i);
 if(del){const i=+del[1]-1;if(!p[i])return;
  if(!confirm('¿Borrar DEFINITIVAMENTE «'+p[i].titulo+'» de la papelera? Sin vuelta atrás.'))return;
  p.splice(i,1);lsSet('chase-papelera',p);toast('Borrado definitivo hecho.');return}
 const i=parseInt(r,10)-1;if(!p[i])return;const x=p[i];
 const c=await api('/api/chats/new',{method:'POST',body:JSON.stringify({title:x.titulo})});
 chats[c.id]=c;await loadList();await openChat(c.id);
 const texto=(x.turns||[]).map(t=>'Tú: '+t.user+'\nChase: '+t.assistant).join('\n\n');
 adjuntos.push({nombre:'restaurado-'+x.titulo+'.md',texto:texto});pintarChips();
 m.value='Restauré este chat desde la papelera (va adjunto). Sigamos desde ahí: ';
 cuenta();m.focus();
 p.splice(i,1);lsSet('chase-papelera',p);
 toast('Chat restaurado como chat nuevo con su hilo adjunto.')}
$('btnPapelera').onclick=abrirPapelera;
/* D29: espacios de trabajo guardados */
function abrirEspacios(){const esp=lsGet('chase-espacios',[]);
 const lista=esp.map((w,i)=>(i+1)+'. '+w.nombre).join('\n');
 const r=prompt('Espacios guardados:\n'+(lista||'(ninguno)')+
  '\n\nEscribe un número para restaurar, o «guardar: nombre» para guardar el actual.','guardar: ');
 if(!r)return;
 if(r.toLowerCase().startsWith('guardar:')){const nombre=r.slice(8).trim();if(!nombre)return;
  const w={nombre:nombre,chat:active,view:view,
   inspector:$('inspector').classList.contains('show')};
  if(!dValidWorkspace(w)){toast('Espacio no válido.');return}
  esp.push(w);lsSet('chase-espacios',esp);toast('Espacio «'+nombre+'» guardado.');return}
 const w=esp[parseInt(r,10)-1];if(!w)return;
 openChat(w.chat).then(()=>{show(w.view||'chat');
  $('inspector').classList.toggle('show',!!w.inspector);
  toast('Espacio «'+w.nombre+'» restaurado.')})}
$('btnEspacios').onclick=abrirEspacios;
/* D41 (lectura): memoria visible con origen y fecha */
async function cargarMemoria(){try{const j=await api('/api/notes');
 const notas=(j.notes||[]).slice(0,8);
 $('inspMemoria').innerHTML=notas.length?notas.map(n=>
  '<div class="kv"><span>'+esc(n.title)+'</span><b>'+
  new Date(n.updated).toLocaleDateString('es-CO')+' · cerebro</b></div>').join('')
  :'<p class="sub">Sin notas en el cerebro todavía.</p>'}
 catch(e){$('inspMemoria').innerHTML='<p class="sub">No pude leer la memoria: '+esc(String(e))+'</p>'}}
/* D42: instrucción permanente por chat */
let instrucciones=lsGet('chase-instrucciones',{});
function editarInstruccion(){const actual=instrucciones[active]||'';
 const r=prompt('Instrucción permanente SOLO para este chat/proyecto (vacío = quitarla).'+
  '\nViaja visible al inicio de cada mensaje de este chat:',actual);
 if(r===null)return;
 if(r.trim())instrucciones[active]=r.trim();else delete instrucciones[active];
 lsSet('chase-instrucciones',instrucciones);
 toast(r.trim()?'Instrucción guardada para este chat.':'Instrucción quitada.')}
$('btnInstruccion').onclick=editarInstruccion;
/* D50: plantillas personales versionadas */
function plantillasPersonales(){return lsGet('chase-plantillas',[])}
function nuevaPlantilla(){const nombre=prompt('Nombre de tu plantilla:','');if(!nombre)return;
 const texto=prompt('Texto (usa {{variable}} para huecos a rellenar):','');if(!texto)return;
 const ps=plantillasPersonales();
 const i=ps.findIndex(p=>p.nombre===nombre);
 if(i>=0)ps[i]=dPushVersion(ps[i],texto,new Date().toISOString());
 else ps.push({nombre:nombre,texto:texto,versiones:[]});
 lsSet('chase-plantillas',ps);
 toast('Plantilla «'+nombre+'» guardada. Úsala con 💡 Plantillas o /');}
function exportarPlantillas(){const ps=plantillasPersonales();
 if(!ps.length){toast('Todavía no tienes plantillas personales.');return}
 descargarTexto('chase-plantillas.json',JSON.stringify(ps,null,2),'application/json');
 toast('Plantillas exportadas (con su historial de versiones).')}
$('setRestaurarCards').onclick=()=>{cardsOcultas.clear();
 lsSet('chase-cards-ocultas',[]);pintarCards();toast('Todas las acciones rápidas de vuelta.')};
/* restaurar estado de ventana al abrir (D1) */
(function(){const est=lsGet('chase-estado-ventana',null);
 if(est&&est.chat)active=est.chat;
 if(est&&est.anchoInspector){$('inspector').style.width=est.anchoInspector;
  $('inspector').style.flex='0 0 '+est.anchoInspector}
 if(est&&est.inspector)$('inspector').classList.add('show');
 estadoRed()})();

pintarPaletaSinNotas=pintarPaleta;
loadList().then(()=>openChat(active));cuenta();
setInterval(()=>{if(!$('buscar').value)loadList()},15000);
</script></body></html>`
