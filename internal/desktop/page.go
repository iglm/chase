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
<meta name="theme-color" content="#0e1411">
<meta name="mobile-web-app-capable" content="yes">
<meta name="apple-mobile-web-app-capable" content="yes">
<meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">
<meta name="apple-mobile-web-app-title" content="Chase">
<link rel="manifest" href="/manifest.webmanifest?token=__TOKEN__">
<link rel="apple-touch-icon" href="/icon.png">
<link rel="icon" type="image/png" href="/icon.png">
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
.modelo-card details summary{cursor:pointer;font-weight:700;font-size:13.5px;color:var(--mut);padding:2px 0}
.modelo-card details summary:hover{color:var(--txt)}
.modelo-card details[open] summary{margin-bottom:8px;color:var(--txt)}
.modelo-card details label,.modelo-card details .modelo-btns{margin-top:8px}
/* primer éxito: modo local sin clave, recomendado por defecto */
#primerExito{border:1px solid var(--acc);background:var(--panel2);border-radius:18px;padding:16px 18px;margin:2px 0 12px}
#primerExito h2{margin:0 0 6px;font-size:19px}
#primerExito p{color:var(--mut);line-height:1.55;margin:6px 0}
#primerExito .rec{font-size:11px;color:var(--acc);border:1px solid var(--acc);border-radius:999px;padding:2px 9px;vertical-align:middle;margin-left:8px;white-space:nowrap}
.primer-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(190px,1fr));gap:9px;margin:12px 0}
.primer-grid button{text-align:left;border:1px solid var(--line);background:var(--card);color:var(--txt);border-radius:15px;padding:14px;line-height:1.4}
.primer-grid button:hover{border-color:var(--acc);transform:translateY(-1px)}
.primer-grid b{display:block;font-size:16px;margin-bottom:3px}.primer-grid span{color:var(--mut);font-size:12.5px}
.primer-nav{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
.primer-nav .sp{flex:1}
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

/* ---------- capa moderna: estado vivo, acciones, accesibilidad ---------- */
:root{--shadow:0 10px 30px rgba(0,0,0,.28);--radius:16px}
body.light{--shadow:0 10px 26px rgba(30,60,40,.14)}
header{background:linear-gradient(180deg,var(--panel2),var(--panel));box-shadow:var(--shadow)}
.tbtn,.cbtn,.card,.chat-item,.nota{transition:border-color .15s,background .15s,transform .15s}
.skip{position:absolute;left:-9999px;top:0;background:var(--acc);color:#07130b;font-weight:800;
padding:11px 18px;border-radius:0 0 14px 0;z-index:120}
.skip:focus{left:0}
#scrim{display:none;position:fixed;inset:0;background:rgba(0,0,0,.5);z-index:45}
#scrim.show{display:block}
#estadoVivo{display:flex;gap:8px;flex-wrap:wrap;align-items:stretch;margin:0 0 10px}
.ev{display:flex;align-items:center;gap:8px;border:1px solid var(--line);background:var(--panel);
border-radius:13px;padding:7px 12px;font-size:12.5px;color:var(--mut);min-height:38px}
.ev b{color:var(--txt);font-size:13px}
.ev .led{width:9px;height:9px;border-radius:50%;background:var(--acc);flex:0 0 9px}
.ev.off .led{background:var(--bad)}
.ev .mini{width:92px;height:8px;background:var(--panel2);border:1px solid var(--line);
border-radius:99px;overflow:hidden}
.ev .mini i{display:block;height:100%;width:0;background:var(--acc);transition:width .4s}
.ev.aviso{border-color:var(--warn)}.ev.aviso .mini i{background:var(--warn)}
.ev.agotado{border-color:var(--bad)}.ev.agotado .mini i{background:var(--bad)}
button.ev{cursor:pointer;text-align:left}button.ev:hover{border-color:var(--acc)}
#accionesRapidas{display:grid;grid-template-columns:repeat(4,1fr);gap:9px;margin:0 0 12px}
.qa{text-align:left;border:1px solid var(--line);background:linear-gradient(160deg,var(--card),var(--panel2));
color:var(--txt);border-radius:var(--radius);padding:13px 14px;line-height:1.35;box-shadow:var(--shadow)}
.qa:hover{border-color:var(--acc);transform:translateY(-1px)}
.qa b{display:block;font-size:15.5px;margin-bottom:2px}.qa span{color:var(--mut);font-size:12.5px}
.qa kbd{float:right;background:var(--panel);border:1px solid var(--line);border-bottom-width:3px;
border-radius:6px;padding:0 6px;font-size:11px;color:var(--mut);font-family:inherit}
.ruta{border:1px solid var(--acc);color:var(--acc);border-radius:999px;padding:2px 9px;font-weight:700}
.ruta.local{border-color:var(--line);color:var(--mut)}
.chat-item[aria-current="true"]{box-shadow:inset 3px 0 0 var(--acc)}
#log{scrollbar-width:thin}aside,main,#inspector{scrollbar-width:thin}
.msg{box-shadow:0 2px 10px rgba(0,0,0,.12)}
#composer{box-shadow:var(--shadow)}#composer:focus-within{border-color:var(--acc)}
body.side-collapsed aside#side{display:none}
@media(max-width:820px){
 #accionesRapidas{grid-template-columns:1fr 1fr}
 #btnSidebar{display:none}
 .tbtn,.cbtn,.iconbtn{min-height:44px}
 .ev{flex:1 1 44%}
 #estadoVivo{gap:6px}
}
@media(prefers-reduced-motion:reduce){
 *,*::before,*::after{animation-duration:.01ms!important;transition-duration:.01ms!important;
 scroll-behavior:auto!important}
}
@media(forced-colors:active){
 .pill .led,.dot,.ev .led{forced-color-adjust:none;background:Highlight}
 .chat-item.active,.card:hover{outline:2px solid Highlight}
}
</style></head><body>
<a class="skip" href="#contenido">Saltar a la conversación</a><div id="app">
<header>
<button id="menuBtn" class="tbtn" aria-label="Abrir lista de chats" aria-expanded="false" aria-controls="side">☰</button>
<button id="btnSidebar" class="tbtn" title="Mostrar u ocultar la lista de chats (Alt+S)" aria-label="Mostrar u ocultar la lista de chats" aria-expanded="true" aria-controls="side" aria-keyshortcuts="Alt+S">◧</button>
<div class="brand">
<div><b>Chase Desktop</b><small>Local en tu computador · lo frecuente cuesta 0 tokens</small></div></div>
<span class="pill" id="salud" role="status"><span class="led"></span><span id="saludTxt">conectando…</span></span>
<button class="tbtn primary" id="btnNuevo">＋ Nuevo chat</button>
<button class="tbtn" id="btnGrafo">🕸 Grafo</button>
<button class="tbtn" id="btnTools">🧰 Herramientas</button>
<button class="tbtn" id="btnConn">🔌 Conectores</button>
<button class="tbtn" id="btnStatus">📊 Estado</button>
<button class="tbtn" id="btnNotas">📓 Notas</button>
<button class="tbtn" id="btnPaleta" title="Paleta de comandos (Ctrl+K)" aria-keyshortcuts="Control+K">⌘ Comandos</button>
<button class="tbtn" id="btnExportar" title="Descargar este chat en Markdown">⬇ Exportar</button>
<button class="tbtn" id="btnPanel" title="Panel de estado vivo">📌 Panel</button>
<button class="tbtn" id="btnAjustes" title="Ajustes de la interfaz">⚙️</button>
<button class="tbtn" id="btnTema" title="Tema claro u oscuro (Alt+T)" aria-label="Cambiar tema claro u oscuro" aria-pressed="false" aria-keyshortcuts="Alt+T">🌙</button>
<button class="tbtn" id="btnMenos" title="Letra más pequeña" aria-label="Letra más pequeña">A−</button>
<button class="tbtn" id="btnMas" title="Letra más grande" aria-label="Letra más grande">A＋</button>
<button class="tbtn" id="btnAyuda">❓ Ayuda</button>
</header>
<div id="wrap">
<aside id="side" aria-label="Chats y accesos rápidos">
<div class="modelo-card" aria-label="Proveedor y modelo activos">
<details id="avanzadoProveedor">
<summary>⚙️ Avanzado: proveedor y modelo (opcional)</summary>
<p class="sub">Chase ya trabaja en modo local sin clave. Esto solo hace falta si quieres conectar un modelo externo.</p>
<p class="sub" id="modeloActivo">Cargando estado…</p>
<label>Proveedor<select id="selProveedor" aria-label="Cambiar de proveedor"></select></label>
<label>Modelo diario<select id="selModelo" aria-label="Cambiar de modelo"></select></label>
<div class="modelo-btns">
<button class="cbtn" id="btnCambiarProveedor">Cambiar proveedor</button>
<button class="cbtn" id="btnCambiarModelo">Cambiar modelo</button>
<button class="cbtn" id="btnProbarApi">Probar conexión</button>
</div>
<p class="sub" id="modeloMsg" role="status"></p>
</details>
</div>
<button class="bigbtn" id="btnPrimerExito">🐶 Primer éxito sin clave</button>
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
<main id="contenido" tabindex="-1">
<h1 id="titulo">Chat principal</h1>
<div id="estado" role="status">Habla normal, sin comandos. Puedes cambiar de chat mientras otro responde: trabajan en paralelo.</div>

<div id="estadoVivo" aria-label="Estado vivo: proveedor, modelo, presupuesto y ruta">
<span class="ev" id="evModelo"><span class="led"></span><span>Proveedor <b>cargando…</b></span></span>
<span class="ev" id="evPresupuesto" title="Presupuesto diario de tokens del modelo"><span>Presupuesto hoy</span><span class="mini" role="progressbar" aria-label="Presupuesto diario usado" aria-valuemin="0" aria-valuemax="100" aria-valuenow="0" id="evBarra"><i id="evBarraFill"></i></span><b id="evPresupuestoTxt">—</b></span>
<span class="ev" id="evTokens" title="Tokens de modelo: hoy y en esta sesión desktop">🎟 <span>Hoy <b id="evHoy">0</b> · sesión <b id="evSesion">0</b></span></span>
<span class="ev" id="evRuta" title="Ruta de la última respuesta: local a 0 tokens o modelo">🧭 <span>Última ruta <b id="evRutaTxt">—</b></span></span>
<button class="ev" id="evPanel" title="Abrir el panel de estado vivo (Alt+P)">📌 Panel completo</button>
</div>
<section class="view show" id="viewChat">
<div id="accionesRapidas" aria-label="Acciones rápidas">
<button class="qa" id="qaDosis"><kbd>Alt+D</kbd><b>🌱 Dosis</b><span>Plantas × gramos, en kg y arrobas, a 0 tokens.</span></button>
<button class="qa" id="qaCuentas"><kbd>Alt+C</kbd><b>🧮 Cuentas</b><span>Multiplicaciones y porcentajes aquí mismo.</span></button>
<button class="qa" id="qaPreguntar"><kbd>Alt+Q</kbd><b>💬 Preguntar</b><span>En lenguaje normal, sin comandos ni clave.</span></button>
<button class="qa" id="qaBuscar"><kbd>Alt+B</kbd><b>🔎 Buscar</b><span>En tus chats y mensajes guardados.</span></button>
</div>
<div id="primerExito" aria-label="Primer éxito en modo local sin clave">
<div id="primerPaso1">
<h2>🐶 Empieza ya, sin clave<span class="rec">recomendado · por defecto</span></h2>
<p>Este es el <b>modo local</b>: Chase responde en tu computador, a <b>0 tokens</b> y sin conectar
ningún proveedor. Toca una y mira tu primer resultado al instante; conectar un modelo externo es
opcional y queda en «Avanzado».</p>
<div class="primer-grid">
<button id="primerDosis"><b>🌱 Calcular una dosis</b><span>1.250 plantas a 80 g por planta, en kg y arrobas, verificada.</span></button>
<button id="primerCuentas"><b>🧮 Hacer cuentas</b><span>14 sacos a $180.000, calculado aquí mismo, sin internet.</span></button>
<button id="primerPreguntar"><b>💬 Preguntar algo</b><span>Escribe tu pregunta en lenguaje normal; lo local responde sin clave.</span></button>
</div>
<div class="primer-nav">
<button class="cbtn" id="primerAvanzado">⚙️ Avanzado: conectar un proveedor</button>
<span class="sp"></span>
<button class="cbtn" id="primerSaltar">Saltar por ahora</button>
</div>
</div>
<div id="primerPaso2" hidden>
<h2>⚙️ Avanzado: proveedor y modelo</h2>
<p>Conectar un proveedor es <b>opcional</b>: sirve para redactar y razonar con un modelo externo.
El modo local sin clave sigue funcionando igual para dosis, cuentas y tus archivos. El selector
vive colapsado en la barra lateral, en «Avanzado: proveedor y modelo», para que no estorbe.</p>
<div class="primer-nav">
<button class="cbtn" id="primerAtras">← Atrás</button>
<button class="cbtn" id="primerProveedor">Abrir el selector de proveedor</button>
<span class="sp"></span>
<button class="cbtn" id="primerSaltar2">Saltar por ahora</button>
</div>
</div>
</div>
<div id="dash" aria-label="Resumen vivo de Chase"></div>
<div id="log" role="log" aria-label="Conversación" aria-live="polite"></div>
<div id="cards">
<h3>⚡ Acciones rápidas · tocan y Chase trabaja a 0 tokens</h3>
<div class="grid" id="cardGrid"></div>
</div>
<div id="slash" role="listbox" aria-label="Plantillas rápidas"></div>
<div id="composer">
<div id="chips"></div>
<input type="file" id="archivo" multiple accept=".txt,.md,.markdown,.csv,.tsv,.json,.log,.py,.go,.js,.ts,.html,.css,.yaml,.yml,.toml,.xml,.sh,.sql,.ini,.cfg" hidden>
<textarea id="m" placeholder="Escríbele a Chase… (Enter envía · Shift+Enter baja de línea · arrastra o pega un archivo de texto)" aria-label="Mensaje para Chase"></textarea>
<div class="crow">
<button class="cbtn" id="btnAdjuntar" title="Adjuntar un archivo de texto (o arrástralo a la ventana)">📎 Adjuntar</button>
<button class="cbtn" id="btnPlantillas" title="Plantillas de mensajes útiles">💡 Plantillas</button>
<button class="cbtn" id="btnMic" title="Dictar por voz si el navegador lo permite">🎙 Dictar</button>
<button class="cbtn" id="btnFuerte" title="Usar el modelo fuerte solo en este mensaje">💪 Modelo fuerte</button>
<button class="cbtn" id="btnLimpiar" title="Limpiar el texto escrito">🧹 Limpiar</button>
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
<aside id="inspector" aria-label="Panel de estado vivo">
<h2>📌 Estado vivo · 0 tokens</h2>
<div class="statgrid" id="inspStats"></div>
<div><h2>Tokens de hoy</h2><div class="bar" style="margin-top:7px"><i id="inspBar"></i></div>
<div class="kv"><span>Usados / límite diario</span><b id="inspTok">—</b></div></div>
<div><h2>Modelo</h2><div id="inspModelo"></div></div>
<div><h2>Cerebro y chats</h2><div id="inspCerebro"></div></div>
<button class="bigbtn" id="inspRefrescar">↻ Actualizar panel</button>
<button class="bigbtn" id="inspNotas">📓 Abrir mis notas</button>
<button class="bigbtn" id="inspGrafo">🕸 Ver grafo</button>
<p class="sub">El panel lee el estado real de este Chase en tu computador. Nunca muestra claves.</p>
</aside>
</div></div>
<div id="scrim" aria-hidden="true"></div>
<div id="drop" aria-hidden="true">📎 Suelta el archivo de texto y Chase lo adjunta al mensaje</div>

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
<kbd>Ctrl</kbd>+<kbd>K</kbd> paleta de comandos · <kbd>Alt</kbd>+<kbd>N</kbd> chat nuevo · <kbd>Alt</kbd>+<kbd>G</kbd> grafo · <kbd>Alt</kbd>+<kbd>O</kbd> notas · <kbd>Alt</kbd>+<kbd>P</kbd> panel · <kbd>Alt</kbd>+<kbd>D</kbd> dosis · <kbd>Alt</kbd>+<kbd>C</kbd> cuentas · <kbd>Alt</kbd>+<kbd>Q</kbd> preguntar · <kbd>Alt</kbd>+<kbd>B</kbd> buscar · <kbd>Alt</kbd>+<kbd>S</kbd> lista de chats · <kbd>Alt</kbd>+<kbd>T</kbd> tema · <kbd>Ctrl</kbd>+<kbd>/</kbd> esta ayuda · <kbd>Esc</kbd> cierra paneles. Escribe <kbd>/</kbd> en el mensaje para plantillas y arrastra o pega un archivo de texto para adjuntarlo. La tira superior muestra proveedor, modelo, presupuesto del día, tokens y la ruta de la última respuesta.</p>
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
<button class="cbtn" id="setClaro">☀️ Claro</button><button class="cbtn" id="setOscuro">🌙 Oscuro</button></div>
<div class="setrow"><label>Color de acento</label><div class="swatches" id="swatches"></div></div>
<div class="setrow"><label>Vista compacta (más mensajes en pantalla)</label>
<input type="checkbox" id="setCompacto" style="width:22px;height:22px"></div>
<div class="setrow"><label>Enter envía el mensaje (si no, Ctrl+Enter)</label>
<input type="checkbox" id="setEnter" checked style="width:22px;height:22px"></div>
<div class="setrow"><label>Mostrar resumen vivo y acciones rápidas</label>
<input type="checkbox" id="setCards" checked style="width:22px;height:22px"></div>
<div class="setrow"><label>Tamaño de letra</label>
<button class="cbtn" id="setMenos">A−</button><b id="setFs">16</b><button class="cbtn" id="setMas">A＋</button></div>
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
 if(window.innerWidth<=820&&typeof cerrarSideMovil==='function')cerrarSideMovil()}
/* ---------- sidebar ---------- */
function item(c){
 const row=document.createElement('div');row.className='chat-row';
 const b=document.createElement('button');b.className='chat-item'+(c.id===active?' active':'');
 let mark='';if(pending[c.id])mark='<span class="spin" title="Respondiendo"></span>';
 else if(unread[c.id])mark='<span class="dot" title="Novedades sin leer"></span>';
 const hint=c.kind==='canal'?'Conversación del canal, solo visualización':(c.preview||'');
 if(c.id===active)b.setAttribute('aria-current','true');
 b.setAttribute('aria-label','Abrir chat '+c.title+(unread[c.id]?' (novedades sin leer)':''));
 b.innerHTML='<span class="t">'+esc(c.title)+(hint?'<span class="hint">'+esc(hint)+'</span>':'')+'</span>'+mark;
 b.onclick=()=>{show('chat');openChat(c.id)};
 row.appendChild(b);
 if(c.kind==='paralelo'){
  const pin=document.createElement('button');pin.className='iconbtn'+(pins.has(c.id)?' pin':'');
  pin.textContent=pins.has(c.id)?'⭐':'☆';pin.title=pins.has(c.id)?'Desfijar chat':'Fijar chat arriba';pin.setAttribute('aria-label',pin.title+' '+c.title);pin.setAttribute('aria-pressed',pins.has(c.id)?'true':'false');
  pin.onclick=ev=>{ev.stopPropagation();pins.has(c.id)?pins.delete(c.id):pins.add(c.id);
   try{localStorage.setItem('chase-pins',JSON.stringify(Array.from(pins)))}catch(e){}loadList()};
  row.appendChild(pin);
  const rn=document.createElement('button');rn.className='iconbtn';rn.textContent='✏️';rn.title='Renombrar chat';rn.setAttribute('aria-label','Renombrar chat '+c.title);
  rn.onclick=async ev=>{ev.stopPropagation();const t=prompt('Nombre del chat:',c.title);if(!t||!t.trim())return;
   try{await api('/api/chats/rename',{method:'POST',body:JSON.stringify({id:c.id,title:t.trim()})});
   toast('Chat renombrado.');loadList();if(active===c.id)$('titulo').textContent=t.trim()}
   catch(e){toast('No pude renombrar: '+e)}};
  const del=document.createElement('button');del.className='iconbtn';del.textContent='🗑';del.title='Borrar chat paralelo';del.setAttribute('aria-label','Borrar chat '+c.title);
  del.onclick=async ev=>{ev.stopPropagation();
   if(!confirm('¿Borrar el chat «'+c.title+'»? Se borra su hilo de esta pantalla.'))return;
   try{await api('/api/chats/delete',{method:'POST',body:JSON.stringify({id:c.id})});
   delete localMsgs[c.id];toast('Chat borrado.');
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
 const body=document.createElement('div');body.innerHTML=cls==='chase'?md(t):esc(t);d.appendChild(body);
 const bar=document.createElement('div');bar.className='meta';
 if(meta){const rm=String(meta).match(/^ruta (\S+)\s*·?\s*(.*)$/);
  if(rm){const rb=document.createElement('span');rb.className='ruta'+(/local|determin|0/.test(rm[1])?' local':'');
   rb.textContent='🧭 '+rm[1];rb.title='Ruta de esta respuesta';bar.appendChild(rb);
   if(rm[2]){const s=document.createElement('span');s.textContent='🎟 '+rm[2];bar.appendChild(s)}}
  else{const s=document.createElement('span');s.textContent=meta;bar.appendChild(s)}}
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
 d.appendChild(bar);
 log.appendChild(d);d.scrollIntoView({behavior:'smooth',block:'end'});return d}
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
  $('evSesion').textContent=tokSesion.toLocaleString('es-CO');
  $('evRutaTxt').textContent=(j.route||'—')+' · '+((j.input||0)+(j.output||0))+' tokens';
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
CARDS.forEach(c=>{const b=document.createElement('button');b.className='card';
 b.innerHTML='<span class="tag">0 tokens</span><b>'+c[0]+' '+esc(c[1])+'</b><span>'+esc(c[2])+'</span>';
 b.onclick=()=>send(c[3]);$('cardGrid').appendChild(b)});
document.querySelectorAll('[data-q]').forEach(b=>b.onclick=()=>send(b.dataset.q));
/* ---------- primer éxito: local sin clave por defecto ---------- */
function primerPaso(n){$('primerPaso1').hidden=n!==1;$('primerPaso2').hidden=n!==2}
function cerrarPrimer(estado){$('primerExito').style.display='none';
 try{localStorage.setItem('chase-primer-exito',estado)}catch(e){}}
function abrirPrimer(){show('chat');$('primerExito').style.display='block';primerPaso(1);
 $('primerExito').scrollIntoView({behavior:'smooth',block:'start'})}
try{if(localStorage.getItem('chase-primer-exito'))$('primerExito').style.display='none'}catch(e){}
$('btnPrimerExito').onclick=abrirPrimer;
$('primerDosis').onclick=()=>{cerrarPrimer('hecho');
 send('1250 plantas a 80 gramos por planta, ¿cuántas arrobas son?')};
$('primerCuentas').onclick=()=>{cerrarPrimer('hecho');send('cuánto es 14 * 180000')};
$('primerPreguntar').onclick=()=>{cerrarPrimer('hecho');show('chat');
 if(!m.value)m.value='¿Cuánto es el 15% de 200?';cuenta();m.focus();m.select();
 toast('Escribe tu pregunta y envía: lo local responde sin clave y a 0 tokens.')};
$('primerAvanzado').onclick=()=>primerPaso(2);
$('primerAtras').onclick=()=>primerPaso(1);
const saltarPrimer=()=>{cerrarPrimer('omitido');
 toast('Listo: sigues en modo local sin clave. Puedes reabrirlo con «Primer éxito sin clave».')};
$('primerSaltar').onclick=saltarPrimer;$('primerSaltar2').onclick=saltarPrimer;
$('primerProveedor').onclick=()=>{const d=$('avanzadoProveedor');d.open=true;
 if(window.innerWidth<=820)$('side').classList.add('open');
 d.scrollIntoView({behavior:'smooth',block:'start'});$('selProveedor').focus()};
/* ---------- composer ---------- */
function cuenta(){$('cuenta').textContent=m.value.length.toLocaleString('es-CO')+' caracteres · ~'+Math.ceil(m.value.length/4).toLocaleString('es-CO')+' tokens aprox.';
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
function tema(light,guardar){document.body.classList.toggle('light',light);
 $('btnTema').textContent=light?'☀️':'🌙';
 $('btnTema').setAttribute('aria-pressed',light?'true':'false');
 const tc=document.querySelector('meta[name="theme-color"]');
 if(tc)tc.setAttribute('content',light?'#f2f5f0':'#0e1411');
 if(guardar!==false){try{localStorage.setItem('chase-tema',light?'claro':'oscuro')}catch(e){}}}
$('btnTema').onclick=()=>tema(!document.body.classList.contains('light'));
try{const t0=localStorage.getItem('chase-tema');
 tema(t0?t0==='claro':window.matchMedia('(prefers-color-scheme: light)').matches,false)}catch(e){}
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
 if(e.altKey&&e.key.toLowerCase()==='g'){e.preventDefault();abrirGrafo()}
 if(e.altKey&&e.key.toLowerCase()==='d'){e.preventDefault();$('qaDosis').click()}
 if(e.altKey&&e.key.toLowerCase()==='c'){e.preventDefault();$('qaCuentas').click()}
 if(e.altKey&&e.key.toLowerCase()==='q'){e.preventDefault();$('qaPreguntar').click()}
 if(e.altKey&&e.key.toLowerCase()==='b'){e.preventDefault();$('qaBuscar').click()}
 if(e.altKey&&e.key.toLowerCase()==='s'){e.preventDefault();toggleSidebar()}
 if(e.altKey&&e.key.toLowerCase()==='t'){e.preventDefault();$('btnTema').click()}
 if((e.ctrlKey||e.metaKey)&&e.key==='/'){e.preventDefault();$('ayuda').showModal()}
 if(e.key==='Escape'){cerrarSideMovil();
  if($('inspector').classList.contains('show'))togglePanel()}});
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
 const pctEv=(st.budget_used_pct!=null)?st.budget_used_pct:
  (st.daily_limit?Math.min(100,Math.round(100*st.tokens_today/st.daily_limit)):0);
 const estadoEv=st.budget_state||(st.daily_limit?(pctEv>=100?'agotado':pctEv>=80?'aviso':'ok'):'sin_limite');
 $('evModelo').classList.toggle('off',!st.model_ready);
 $('evModelo').querySelector('span:last-child').innerHTML='Proveedor <b>'+
  esc(st.provider||'local')+'</b> · modelo <b>'+esc(st.model_daily||'sin modelo externo')+'</b>'+
  (st.model_ready?' · listo':' · sin clave (modo local)');
 $('evPresupuesto').className='ev'+(estadoEv==='aviso'||estadoEv==='agotado'?' '+estadoEv:'');
 $('evBarraFill').style.width=pctEv+'%';
 $('evBarra').setAttribute('aria-valuenow',String(pctEv));
 $('evPresupuestoTxt').textContent=st.daily_limit?
  fmtN(st.tokens_today)+' / '+fmtN(st.daily_limit)+' ('+pctEv+'% · quedan '+
  fmtN(st.tokens_remaining!=null?st.tokens_remaining:Math.max(0,st.daily_limit-st.tokens_today))+')'
  :'sin límite diario';
 $('evHoy').textContent=fmtN(st.tokens_today);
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
  d.innerHTML='📎 '+esc(a.nombre)+' ('+Math.max(1,Math.round(a.texto.length/102.4)/10)+' KB)';
  const x=document.createElement('button');x.textContent='✕';x.title='Quitar adjunto';x.setAttribute('aria-label','Quitar adjunto '+a.nombre);
  x.onclick=()=>{adjuntos.splice(i,1);pintarChips()};d.appendChild(x);c.appendChild(d)})}
async function adjuntarArchivos(files){let ok=0;
 for(const f of files){if(f.size>2*1024*1024){toast('«'+f.name+'» pasa de 2 MB: no lo adjunto.');continue}
  try{const texto=await f.text();
   if(texto.includes('\u0000')){toast('«'+f.name+'» no es texto legible.');continue}
   adjuntos.push({nombre:f.name,texto:texto.slice(0,300000)});ok++}
  catch(e){toast('No pude leer «'+f.name+'».')}}
 pintarChips();if(ok){toast(ok+' archivo(s) adjunto(s). Escribe qué quieres que haga con eso.');m.focus()}}
$('btnAdjuntar').onclick=()=>$('archivo').click();
$('archivo').addEventListener('change',e=>{adjuntarArchivos(e.target.files);e.target.value=''});
let dragN=0;
const traeArchivos=e=>e.dataTransfer&&Array.from(e.dataTransfer.types||[]).includes('Files');
window.addEventListener('dragenter',e=>{if(!traeArchivos(e))return;e.preventDefault();dragN++;$('drop').classList.add('show')});
window.addEventListener('dragleave',e=>{if(!traeArchivos(e))return;dragN--;if(dragN<=0){dragN=0;$('drop').classList.remove('show')}});
window.addEventListener('dragover',e=>{if(traeArchivos(e))e.preventDefault()});
window.addEventListener('drop',e=>{if(!traeArchivos(e))return;e.preventDefault();dragN=0;$('drop').classList.remove('show');
 show('chat');adjuntarArchivos(e.dataTransfer.files)});
document.addEventListener('paste',e=>{const fs=e.clipboardData&&e.clipboardData.files;
 if(fs&&fs.length){e.preventDefault();show('chat');adjuntarArchivos(fs)}});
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
 PLANTILLAS.filter(p=>!f||p[0].toLowerCase().includes(f)).forEach(p=>{
  const b=document.createElement('button');b.setAttribute('role','option');
  b.innerHTML='<b>'+esc(p[0])+'</b><small>'+esc(p[1].trim().slice(0,90))+'…</small>';
  b.onclick=()=>{m.value=p[1];ocultarSlash();cuenta();m.focus()};el.appendChild(b)});
 el.classList.toggle('show',el.children.length>0)}
function ocultarSlash(){$('slash').classList.remove('show')}
$('btnPlantillas').onclick=()=>{$('slash').classList.contains('show')?ocultarSlash():mostrarSlash('')};
m.addEventListener('input',()=>{const v=m.value;
 if(v.startsWith('/')&&!v.includes('\n'))mostrarSlash(v.slice(1));else ocultarSlash()});
/* ---------- paleta de comandos ---------- */
let paletaSel=0,paletaItems=[];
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
 ['🌱','Calcular una dosis','Alt+D',()=>$('qaDosis').click()],
 ['🧮','Hacer cuentas','Alt+C',()=>$('qaCuentas').click()],
 ['🔎','Buscar en chats','Alt+B',()=>$('qaBuscar').click()],
 ['📎','Adjuntar archivo de texto','',()=>$('archivo').click()],
 ['⚙️','Ajustes de la interfaz','',()=>$('ajustes').showModal()],
 ['❓','Ayuda','',()=>$('ayuda').showModal()]];
 Object.values(chats).forEach(c=>base.push(['💬','Ir al chat: '+c.title,c.kind,
  ()=>{show('chat');openChat(c.id)}]));
 return base}
function pintarPaleta(){const q=$('paletaInput').value.trim().toLowerCase();
 paletaItems=comandos().filter(c=>!q||(c[1]+' '+c[2]).toLowerCase().includes(q));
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
$('setClaro').onclick=()=>tema(true);$('setOscuro').onclick=()=>tema(false);
$('setCompacto').onchange=e=>{prefs.compacto=e.target.checked;aplicarPrefs()};
$('setEnter').onchange=e=>{prefs.enter=e.target.checked;aplicarPrefs();
 toast(prefs.enter?'Enter envía.':'Ahora envías con Ctrl+Enter.')};
$('setCards').onchange=e=>{prefs.cards=e.target.checked;aplicarPrefs()};
$('setMas').onclick=()=>{fs++;aplicarFs();$('setFs').textContent=fs};
$('setMenos').onclick=()=>{fs--;aplicarFs();$('setFs').textContent=fs};
/* ---------- acciones rápidas dosis/cuentas/preguntar/buscar ---------- */
$('qaDosis').onclick=()=>{show('chat');
 if(!m.value)m.value='1250 plantas a 80 gramos por planta, ¿cuántas arrobas son?';
 cuenta();m.focus();m.select();
 toast('Ajusta plantas y gramos, y envía: se calcula local, a 0 tokens.')};
$('qaCuentas').onclick=()=>{show('chat');
 if(!m.value)m.value='cuánto es 14 * 180000';
 cuenta();m.focus();m.select();
 toast('Escribe la cuenta y envía: se resuelve aquí mismo.')};
$('qaPreguntar').onclick=()=>{show('chat');m.focus();
 if(!m.value)toast('Pregunta en lenguaje normal; lo local responde sin clave.')};
$('qaBuscar').onclick=()=>{if(window.innerWidth<=820)abrirSideMovil();
 else document.body.classList.remove('side-collapsed');
 const b=$('buscar');b.focus();b.select()};
$('evPanel').onclick=()=>togglePanel();
/* ---------- sidebar: colapsable en escritorio, cajón en móvil ---------- */
function abrirSideMovil(){$('side').classList.add('open');$('scrim').classList.add('show');
 $('menuBtn').setAttribute('aria-expanded','true')}
function cerrarSideMovil(){$('side').classList.remove('open');$('scrim').classList.remove('show');
 $('menuBtn').setAttribute('aria-expanded','false')}
function toggleSidebar(){if(window.innerWidth<=820){
  $('side').classList.contains('open')?cerrarSideMovil():abrirSideMovil();return}
 const col=document.body.classList.toggle('side-collapsed');
 $('btnSidebar').setAttribute('aria-expanded',col?'false':'true');
 try{localStorage.setItem('chase-sidebar',col?'oculta':'visible')}catch(e){}}
$('btnSidebar').onclick=toggleSidebar;
$('menuBtn').onclick=()=>$('side').classList.contains('open')?cerrarSideMovil():abrirSideMovil();
$('scrim').onclick=cerrarSideMovil;
try{if(localStorage.getItem('chase-sidebar')==='oculta'&&window.innerWidth>820){
 document.body.classList.add('side-collapsed');
 $('btnSidebar').setAttribute('aria-expanded','false')}}catch(e){}
aplicarPrefs();cargarStatus();setInterval(cargarStatus,30000);

loadList().then(()=>openChat(active));cuenta();
setInterval(()=>{if(!$('buscar').value)loadList()},15000);
</script>
<script>
// PWA: registra el service worker solo en contexto seguro
// (HTTPS o localhost); en HTTP de LAN el acceso a pantalla de
// inicio funciona igual, sin cache offline.
if ('serviceWorker' in navigator && window.isSecureContext) {
  navigator.serviceWorker.register('/sw.js').catch(function(){});
}
</script></body></html>`
