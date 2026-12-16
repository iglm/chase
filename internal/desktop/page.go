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
<title>Chase Desktop</title><link rel="icon" href="/chase-foto.jpg"><style>
:root{--bg:#0e1411;--panel:#141c17;--panel2:#1a241d;--card:#1d2620;--line:#2b3d31;--txt:#eef3ee;--mut:#9fb3a4;--acc:#57b96e;--acc2:#245c36;--warn:#ffd54f;--bad:#e57373;--fs:16px}
body.light{--bg:#f2f5f0;--panel:#ffffff;--panel2:#eef3ee;--card:#ffffff;--line:#cfdccf;--txt:#16211a;--mut:#5b6f60;--acc:#2e8b47;--acc2:#dff0e2}
*{box-sizing:border-box}html,body{height:100%}body{font-family:system-ui,"Segoe UI",Arial,sans-serif;margin:0;background:var(--bg);color:var(--txt);font-size:var(--fs)}
button{font:inherit;cursor:pointer}button:focus-visible,input:focus-visible,textarea:focus-visible,select:focus-visible{outline:3px solid var(--warn);outline-offset:2px}
#app{display:flex;flex-direction:column;height:100vh;height:100dvh}
/* ---------- top bar ---------- */
header{display:flex;align-items:center;gap:10px;padding:8px 14px;background:var(--panel);border-bottom:1px solid var(--line);flex-wrap:wrap;z-index:30}
header .brand{display:flex;align-items:center;gap:10px;margin-right:auto}
header .brand img{width:44px;height:44px;border-radius:50%;object-fit:cover;box-shadow:0 0 0 2px var(--acc)}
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
#hero{width:100%;aspect-ratio:16/10;border-radius:18px;object-fit:cover;display:block;box-shadow:0 12px 34px rgba(0,0,0,.45),0 0 0 2px var(--acc)}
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
/* help dialog */
dialog{border:1px solid var(--line);background:var(--panel);color:var(--txt);border-radius:18px;max-width:640px;width:92vw;padding:22px 26px;line-height:1.6}
dialog::backdrop{background:rgba(0,0,0,.55)}dialog h2{margin-top:0}dialog kbd{background:var(--panel2);border:1px solid var(--line);
border-bottom-width:3px;border-radius:6px;padding:1px 7px;font-family:inherit}
#toast{position:fixed;left:50%;bottom:26px;transform:translateX(-50%) translateY(80px);background:var(--acc2);color:var(--txt);
border:1px solid var(--acc);border-radius:13px;padding:11px 18px;font-weight:600;transition:transform .25s;z-index:60;max-width:92vw;text-align:center}
#toast.show{transform:translateX(-50%)}
@media(max-width:820px){
 #menuBtn{display:inline-block}
 aside{position:fixed;top:0;bottom:0;left:0;z-index:50;transform:translateX(-105%);transition:transform .25s;width:300px;box-shadow:0 0 60px rgba(0,0,0,.5)}
 aside.open{transform:none}
 main{padding:12px}.msg{max-width:97%}header .brand small{display:none}
 .tbtn{padding:8px 10px;font-size:13.5px}
}
</style></head><body><div id="app">
<header>
<button id="menuBtn" class="tbtn" aria-label="Abrir menú">☰</button>
<div class="brand"><img src="/chase-foto.jpg" alt="Chase, el Shih Tzu de la casa">
<div><b>Chase Desktop</b><small>Local en tu computador · lo frecuente cuesta 0 tokens</small></div></div>
<span class="pill" id="salud"><span class="led"></span><span id="saludTxt">conectando…</span></span>
<button class="tbtn primary" id="btnNuevo">＋ Nuevo chat</button>
<button class="tbtn" id="btnGrafo">🕸 Grafo</button>
<button class="tbtn" id="btnTools">🧰 Herramientas</button>
<button class="tbtn" id="btnConn">🔌 Conectores</button>
<button class="tbtn" id="btnStatus">📊 Estado</button>
<button class="tbtn" id="btnTema" title="Tema claro u oscuro" aria-label="Cambiar tema">🌙</button>
<button class="tbtn" id="btnMenos" title="Letra más pequeña" aria-label="Letra más pequeña">A−</button>
<button class="tbtn" id="btnMas" title="Letra más grande" aria-label="Letra más grande">A＋</button>
<button class="tbtn" id="btnAyuda">❓ Ayuda</button>
</header>
<div id="wrap">
<aside id="side">
<img id="hero" src="/chase-foto.jpg" alt="Chase, el Shih Tzu de la casa, con su moño rojo y turquesa">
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
<div id="estado">Habla normal, sin comandos. Puedes cambiar de chat mientras otro responde: trabajan en paralelo.</div>

<section class="view show" id="viewChat">
<div id="log" aria-live="polite"></div>
<div id="cards">
<h3>⚡ Acciones rápidas · tocan y Chase trabaja a 0 tokens</h3>
<div class="grid" id="cardGrid"></div>
</div>
<div id="composer">
<textarea id="m" placeholder="Escríbele a Chase… (Enter envía · Shift+Enter baja de línea)" aria-label="Mensaje para Chase"></textarea>
<div class="crow">
<button class="cbtn" id="btnMic" title="Dictar por voz si el navegador lo permite">🎙 Dictar</button>
<button class="cbtn" id="btnFuerte" title="Usar el modelo fuerte solo en este mensaje">💪 Modelo fuerte</button>
<button class="cbtn" id="btnLimpiar" title="Limpiar el texto escrito">🧹 Limpiar</button>
<span class="sp"></span><span id="cuenta">0 caracteres</span>
<button id="enviar">Enviar ➤</button>
</div></div>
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
<input id="panelFiltro" type="search" placeholder="Filtrar conectores (mcp, cli, correo…)" aria-label="Filtrar" style="flex:1;min-width:180px">
<button class="cbtn" id="panelAplicar">Aplicar filtro</button>
<button class="cbtn" id="panelVolver">💬 Volver al chat</button>
</div>
<div class="info" id="panelBody">Cargando…</div>
</section>
</main></div></div>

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
<kbd>Ctrl</kbd>+<kbd>K</kbd> buscar · <kbd>Alt</kbd>+<kbd>N</kbd> chat nuevo · <kbd>Alt</kbd>+<kbd>G</kbd> grafo.</p>
<p><b>Privacidad:</b> esta pantalla solo escucha en tu propio computador (127.0.0.1) y pide un token
secreto de sesión en cada llamada. Nada de esto sale a internet por sí solo.</p>
<form method="dialog"><button class="tbtn primary" style="width:100%">Entendido, a trabajar</button></form>
</dialog>
<div id="toast" role="status"></div>
<script>
const TOKEN='__TOKEN__';
let active='desktop:local',chats={},pending={},unread={},localMsgs={},fuerte=false,tokSesion=0,view='chat';
const $=id=>document.getElementById(id);
const log=$('log'),m=$('m');
async function api(path,opt){opt=opt||{};opt.headers=Object.assign({'X-Chase-Token':TOKEN,'Content-Type':'application/json'},opt.headers||{});
const r=await fetch(path,opt);if(!r.ok)throw new Error(await r.text());return r.json()}
function esc(t){const d=document.createElement('div');d.textContent=t||'';return d.innerHTML}
let toastT;function toast(t){const el=$('toast');el.textContent=t;el.classList.add('show');
clearTimeout(toastT);toastT=setTimeout(()=>el.classList.remove('show'),3400)}
/* safe markdown-lite: escape first, then bold/code/links/blocks */
function md(t){let s=esc(t);const BT=String.fromCharCode(96);
 s=s.replace(new RegExp(BT+BT+BT+'([\\s\\S]*?)'+BT+BT+BT,'g'),(a,c)=>'<pre>'+c+'</pre>');
 s=s.replace(new RegExp(BT+'([^'+BT+'\\n]+)'+BT,'g'),'<code>$1</code>');
 s=s.replace(/\*\*([^*\n]+)\*\*/g,'<b>$1</b>');
 s=s.replace(/(https?:\/\/[^\s<]+)/g,'<a href="$1" target="_blank" rel="noopener noreferrer">$1</a>');
 return s}
/* ---------- views ---------- */
function show(v){view=v;
 $('viewChat').classList.toggle('show',v==='chat');
 $('viewGrafo').classList.toggle('show',v==='grafo');
 $('viewPanel').classList.toggle('show',v==='panel');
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
  const rn=document.createElement('button');rn.className='iconbtn';rn.textContent='✏️';rn.title='Renombrar chat';
  rn.onclick=async ev=>{ev.stopPropagation();const t=prompt('Nombre del chat:',c.title);if(!t||!t.trim())return;
   try{await api('/api/chats/rename',{method:'POST',body:JSON.stringify({id:c.id,title:t.trim()})});
   toast('Chat renombrado.');loadList();if(active===c.id)$('titulo').textContent=t.trim()}
   catch(e){toast('No pude renombrar: '+e)}};
  const del=document.createElement('button');del.className='iconbtn';del.textContent='🗑';del.title='Borrar chat paralelo';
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
 if(meta){const s=document.createElement('span');s.textContent=meta;bar.appendChild(s)}
 const cp=document.createElement('button');cp.className='copybtn';cp.textContent='📋 Copiar';
 cp.onclick=()=>{navigator.clipboard&&navigator.clipboard.writeText(t).then(()=>toast('Copiado.'),
  ()=>toast('El navegador no dejó copiar.'))};
 bar.appendChild(cp);d.appendChild(bar);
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
 $('cards').style.display=log.children.length>3?'none':'block';
 loadList()}
async function send(q){q=(q||'').trim();if(!q)return;const id=active;
 if(chats[id]&&chats[id].readonly){toast('Este canal es solo visualización.');return}
 show('chat');m.value='';cuenta();add(q,'me');$('cards').style.display='none';
 const wait=add('Chase está trabajando… 🐾','chase');
 pending[id]=(pending[id]||0)+1;loadList();
 try{const j=await api('/api/chat',{method:'POST',
   body:JSON.stringify({chat_id:id,message:q,strong:fuerte})});
  const meta='ruta '+j.route+' · '+(j.input||0)+'+'+(j.output||0)+' tokens';
  tokSesion+=(j.input||0)+(j.output||0);$('tokTotal').textContent=tokSesion.toLocaleString('es-CO');
  if(active===id){wait.remove();add(j.text||'Sin respuesta','chase',meta)}
  else{wait.remove();unread[id]=true;(localMsgs[id]=localMsgs[id]||[]).push({t:j.text,cls:'chase',meta:meta});
   toast('Chase respondió en otro chat.')}
 }catch(e){const t='Error local: '+e;
  if(active===id){wait.remove();add(t,'chase')}
  else{wait.remove();unread[id]=true;(localMsgs[id]=localMsgs[id]||[]).push({t:t,cls:'chase'})}}
 pending[id]--;if(pending[id]<=0)delete pending[id];loadList();m.focus()}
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
/* ---------- composer ---------- */
function cuenta(){$('cuenta').textContent=m.value.length.toLocaleString('es-CO')+' caracteres';
 m.style.height='auto';m.style.height=Math.min(190,m.scrollHeight)+'px'}
m.addEventListener('input',cuenta);
m.addEventListener('keydown',e=>{if(e.key==='Enter'&&!e.shiftKey){e.preventDefault();send(m.value)}});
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
async function abrirPanel(){show('panel');$('titulo').textContent='🔌 Conectores, MCP y CLI';
 $('estado').textContent='Catálogo local de Chase para esta plataforma. Filtra por palabra: mcp, cli, correo, nube…';
 $('panelBody').textContent='Cargando…';
 try{const f=$('panelFiltro').value.trim();
  const j=await api('/api/connectors'+(f?'?filter='+encodeURIComponent(f):''));
  $('panelBody').textContent=j.text||'Sin resultados para ese filtro.'}
 catch(e){$('panelBody').textContent='No pude cargar conectores: '+e}}
$('btnConn').onclick=abrirPanel;$('panelAplicar').onclick=abrirPanel;
$('panelFiltro').addEventListener('keydown',e=>{if(e.key==='Enter')abrirPanel()});
$('panelVolver').onclick=()=>show('chat');
/* theme + font size, remembered on this computer */
function tema(light){document.body.classList.toggle('light',light);
 $('btnTema').textContent=light?'☀️':'🌙';try{localStorage.setItem('chase-tema',light?'claro':'oscuro')}catch(e){}}
$('btnTema').onclick=()=>tema(!document.body.classList.contains('light'));
try{tema(localStorage.getItem('chase-tema')==='claro')}catch(e){}
let fs=16;try{fs=parseInt(localStorage.getItem('chase-fs')||'16',10)||16}catch(e){}
function aplicarFs(){fs=Math.max(13,Math.min(22,fs));
 document.documentElement.style.setProperty('--fs',fs+'px');
 try{localStorage.setItem('chase-fs',String(fs))}catch(e){}}
$('btnMas').onclick=()=>{fs++;aplicarFs()};$('btnMenos').onclick=()=>{fs--;aplicarFs()};aplicarFs();
/* search + shortcuts + health */
let bt;$('buscar').addEventListener('input',()=>{clearTimeout(bt);bt=setTimeout(loadList,180)});
document.addEventListener('keydown',e=>{
 if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==='k'){e.preventDefault();
  if(window.innerWidth<=820)$('side').classList.add('open');$('buscar').focus()}
 if(e.altKey&&e.key.toLowerCase()==='n'){e.preventDefault();nuevoChat()}
 if(e.altKey&&e.key.toLowerCase()==='g'){e.preventDefault();abrirGrafo()}});
async function salud(){try{const r=await fetch('/api/health');const j=await r.json();
  $('salud').classList.remove('off');$('saludTxt').textContent='Chase '+(j.version||'')+' · local OK'}
 catch(e){$('salud').classList.add('off');$('saludTxt').textContent='sin conexión local'}}
salud();setInterval(salud,20000);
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
loadList().then(()=>openChat(active));cuenta();
setInterval(()=>{if(!$('buscar').value)loadList()},15000);
</script></body></html>`
