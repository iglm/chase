package desktop

// page is the embedded desktop UI: sidebar (Buscar, Chat principal,
// Canales solo visualización, Chats paralelos) + active chat.
// Parallel chats work in parallel for real: sending never blocks
// switching; each chat keeps its own pending state and a dot marks
// replies that arrived while you were in another chat.
const page = `<!doctype html><html lang="es"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Chase Desktop</title><link rel="icon" href="/chase-foto.jpg"><style>
*{box-sizing:border-box}body{font-family:system-ui,Segoe UI,Arial,sans-serif;margin:0;background:#101613;color:#eef3ee}
#app{display:flex;min-height:100vh}
aside{width:300px;flex:0 0 300px;background:#141c17;border-right:1px solid #26352b;padding:16px 12px;display:flex;flex-direction:column;gap:14px}
aside h1{font-size:24px;margin:2px 6px}aside .sub{color:#9fb3a4;font-size:12px;margin:0 6px}#hero{width:100%;aspect-ratio:1;border-radius:20px;object-fit:cover;display:block;box-shadow:0 12px 34px rgba(0,0,0,.5),0 0 0 2px #57b96e}
#buscar{width:100%;padding:11px 12px;border-radius:12px;border:1px solid #33453a;background:#1a241d;color:#fff;font-size:15px}
aside h2{font-size:12px;letter-spacing:.08em;text-transform:uppercase;color:#8fa695;margin:8px 6px 4px}
.chat-item{display:flex;align-items:center;gap:8px;width:100%;text-align:left;background:transparent;border:0;color:#e6efe7;
padding:10px;border-radius:12px;cursor:pointer;font-size:15px}
.chat-item:hover{background:#1d2921}.chat-item.active{background:#245c36}
.chat-item .t{flex:1;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.chat-item .hint{display:block;font-size:12px;color:#9fb3a4;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.dot{width:9px;height:9px;border-radius:50%;background:#7ee08f;flex:0 0 9px}
.spin{width:12px;height:12px;border:2px solid #48624f;border-top-color:#7ee08f;border-radius:50%;animation:sp 1s linear infinite;flex:0 0 12px}
@keyframes sp{to{transform:rotate(360deg)}}
#nuevo{width:100%;padding:11px;border-radius:12px;border:1px dashed #3a5a44;background:#18241c;color:#cfe8d4;font-weight:700;cursor:pointer}
main{flex:1;min-width:0;padding:20px;display:flex;flex-direction:column}
#titulo{font-size:22px;margin:4px 0}#estado{color:#9fb3a4;font-size:13px;margin-bottom:8px}
#log{display:flex;flex-direction:column;gap:12px;margin:16px 0;flex:1}
.msg{padding:14px 16px;border-radius:16px;white-space:pre-wrap;line-height:1.5;max-width:88%}
.me{align-self:flex-end;background:#245c36}.chase{align-self:flex-start;background:#1d2620;border:1px solid #33453a}
.meta{font-size:12px;color:#9fb3a4;margin-top:6px}
form{display:flex;gap:10px;position:sticky;bottom:16px}
textarea{flex:1;min-height:54px;border-radius:14px;border:1px solid #3a4d40;background:#16201a;color:#fff;padding:14px;font-size:16px}
button.enviar{border:0;border-radius:14px;background:#57b96e;color:#07130b;font-weight:700;padding:0 22px;cursor:pointer}
.chips button{background:#223128;color:#dce9de;border:0;border-radius:12px;font-weight:500;padding:9px 12px;margin:0 6px 8px 0;cursor:pointer}
.acciones button{background:transparent;border:1px solid #33453a;color:#cfe8d4;border-radius:10px;padding:6px 10px;cursor:pointer;margin-left:8px}
#grafoBtn{width:100%;padding:11px;border-radius:12px;border:1px solid #3a5a44;background:#1d3325;color:#dff3e3;font-weight:700;cursor:pointer}
#grafo{display:none;flex-direction:column;gap:10px}
#grafoCanvas{width:100%;height:62vh;background:#0d130f;border:1px solid #26352b;border-radius:16px;cursor:grab;touch-action:none}
#grafoInfo{background:#1d2620;border:1px solid #33453a;border-radius:14px;padding:12px;white-space:pre-wrap;line-height:1.5}
.grafo-tools{display:flex;gap:8px;flex-wrap:wrap}.grafo-tools input,.grafo-tools select{padding:10px;border-radius:10px;border:1px solid #33453a;background:#1a241d;color:#fff}
@media(max-width:760px){aside{width:210px;flex-basis:210px}.msg{max-width:96%}}
</style></head><body><div id="app">
<aside>
<img id="hero" src="/chase-foto.jpg" alt="Chase, el Shih Tzu de la casa, con su moño rojo y turquesa"><h1>Chase Desktop</h1><p class="sub">Local en tu computador. Lo frecuente cuesta 0 tokens.</p>
<input id="buscar" type="search" placeholder="Buscar" aria-label="Buscar chats">
<div><h2>Chat principal</h2><div id="principal"></div></div>
<div><h2>Canales</h2><div id="canales"></div></div>
<div><h2>Chats paralelos</h2><div id="paralelos"></div>
<button id="nuevo">+ Nuevo chat paralelo</button></div>
<div><h2>Conocimiento</h2><button id="grafoBtn">🕸 Grafo de interconexiones</button></div>
</aside>
<main>
<div id="titulo">Chat principal</div>
<div id="estado">Habla normal, sin comandos. Puedes cambiar de chat mientras otro responde: trabajan en paralelo.</div>
<div id="grafo">
<div class="grafo-tools"><input id="grafoBuscar" type="search" placeholder="Buscar nodo…" aria-label="Buscar nodo">
<select id="grafoFiltro" aria-label="Filtrar"><option value="">Todo</option><option value="nota">Notas</option><option value="etiqueta">Etiquetas</option><option value="faltante">Faltantes</option><option value="huerfana">Huérfanas</option></select>
<button id="grafoVolver" class="enviar" style="padding:10px 16px">Volver al chat</button></div>
<canvas id="grafoCanvas"></canvas><div id="grafoInfo">Cargando grafo local (0 tokens)…</div></div>
<div id="log"></div>
<div class="chips">
<button data-q="herramientas">Herramientas</button><button data-q="conectores">Conectores/MCP/CLI</button><button data-q="status">Status y saldo</button>
<button data-q="convierte 2 cargas a kilos">2 cargas a kilos</button><button data-q="qué puedes hacer">¿Qué puedes hacer?</button>
</div>
<form id="f"><textarea id="m" placeholder="Escríbele a Chase…" autofocus></textarea><button class="enviar">Enviar</button></form>
</main></div>
<script>
const TOKEN='__TOKEN__';
let active='desktop:local', chats={}, pending={}, unread={}, localMsgs={};
const log=document.getElementById('log'), m=document.getElementById('m');
async function api(path,opt){opt=opt||{};opt.headers=Object.assign({'X-Chase-Token':TOKEN,'Content-Type':'application/json'},opt.headers||{});
const r=await fetch(path,opt); if(!r.ok) throw new Error(await r.text()); return r.json()}
function esc(t){const d=document.createElement('div');d.textContent=t||'';return d.innerHTML}
function item(c){
 const b=document.createElement('button');b.className='chat-item'+(c.id===active?' active':'');
 let mark=''; if(pending[c.id])mark='<span class="spin" title="Respondiendo"></span>';
 else if(unread[c.id])mark='<span class="dot" title="Novedades sin leer"></span>';
 const hint=c.kind==='canal'?'Conversación del canal, solo visualización':(c.preview||'');
 b.innerHTML='<span class="t">'+esc(c.title)+(hint?'<span class="hint">'+esc(hint)+'</span>':'')+'</span>'+mark;
 b.onclick=()=>openChat(c.id); return b}
function renderList(data){
 chats={};
 const fill=(id,arr)=>{const el=document.getElementById(id);el.innerHTML='';
  (arr||[]).forEach(c=>{chats[c.id]=c;el.appendChild(item(c))});
  if(!(arr||[]).length)el.innerHTML='<p class="sub">Sin chats aquí todavía.</p>'};
 fill('principal',data.principal); fill('canales',data.canales); fill('paralelos',data.paralelos)}
async function loadList(){const q=document.getElementById('buscar').value.trim();
 try{renderList(await api('/api/chats'+(q?'?q='+encodeURIComponent(q):'')))}catch(e){}}
function add(t,cls,meta){const d=document.createElement('div');d.className='msg '+cls;d.textContent=t;
 if(meta){const s=document.createElement('div');s.className='meta';s.textContent=meta;d.appendChild(s)}
 log.appendChild(d);d.scrollIntoView({behavior:'smooth'});return d}
async function openChat(id){active=id;unread[id]=false;
 const c=chats[id];document.getElementById('titulo').textContent=c?c.title:'Chat';
 document.getElementById('estado').textContent=(c&&c.readonly)
  ?'Canal, solo visualización: aquí ves el hilo; para hablar usa ese canal o un chat paralelo.'
  :'Habla normal, sin comandos. Puedes cambiar de chat mientras otro responde: trabajan en paralelo.';
 m.disabled=!!(c&&c.readonly);
 log.innerHTML='';
 try{const full=await api('/api/chats?id='+encodeURIComponent(id));
  if(full.summary)add('Resumen de lo anterior:\n'+full.summary,'chase');
  (full.turns||[]).forEach(t=>{add(t.user,'me');add(t.assistant,'chase',t.route?'ruta '+t.route:'')});
  (localMsgs[id]||[]).forEach(x=>add(x.t,x.cls,x.meta));
  if(!full.turns||!full.turns.length)add('Hola, Lucas. Pregúntame normal, sin comandos.','chase');
 }catch(e){add('No pude cargar este chat: '+e,'chase')}
 loadList()}
async function send(q){if(!q.trim())return;const id=active;
 if(chats[id]&&chats[id].readonly)return;
 m.value='';add(q,'me');const wait=add('Chase está pensando…','chase');
 pending[id]=(pending[id]||0)+1;loadList();
 try{const j=await api('/api/chat',{method:'POST',body:JSON.stringify({chat_id:id,message:q})});
  const meta='ruta '+j.route+' · '+(j.input||0)+'+'+(j.output||0)+' tokens';
  if(active===id){wait.textContent=j.text||'Sin respuesta';
   const s=document.createElement('div');s.className='meta';s.textContent=meta;wait.appendChild(s)}
  else{unread[id]=true;(localMsgs[id]=localMsgs[id]||[]).push({t:j.text,cls:'chase',meta:meta})}
 }catch(e){const t='Error local: '+e;
  if(active===id)wait.textContent=t; else{unread[id]=true;(localMsgs[id]=localMsgs[id]||[]).push({t:t,cls:'chase'})}}
 pending[id]--;if(pending[id]<=0)delete pending[id];loadList()}
document.getElementById('f').onsubmit=e=>{e.preventDefault();send(m.value)};
m.onkeydown=e=>{if(e.key==='Enter'&&!e.shiftKey){e.preventDefault();send(m.value)}};
document.querySelectorAll('[data-q]').forEach(b=>b.onclick=()=>send(b.dataset.q));
document.getElementById('nuevo').onclick=async()=>{
 try{const c=await api('/api/chats/new',{method:'POST',body:JSON.stringify({})});
  chats[c.id]=c;await loadList();openChat(c.id);m.focus()}catch(e){alert('No pude crear el chat: '+e)}};
let bt;document.getElementById('buscar').oninput=()=>{clearTimeout(bt);bt=setTimeout(loadList,180)};
// --- Grafo de interconexiones (canvas propio, sin librerías) ---
let grafoData=null,grafoNodes=[],grafoSel=null,grafoScale=1,grafoOX=0,grafoOY=0,grafoDrag=null,grafoPan=null;
const gc=document.getElementById('grafoCanvas'),gx=gc.getContext('2d');
async function abrirGrafo(){document.getElementById('grafo').style.display='flex';
 document.getElementById('log').style.display='none';document.querySelector('.chips').style.display='none';
 document.getElementById('f').style.display='none';document.getElementById('titulo').textContent='🕸 Grafo de interconexiones';
 document.getElementById('estado').textContent='Notas, enlaces y etiquetas de tu cerebro, local y a 0 tokens. Arrastra nodos, rueda para zoom, toca un nodo para ver vecinos.';
 try{grafoData=await api('/api/graph');prepararGrafo()}catch(e){document.getElementById('grafoInfo').textContent='No pude cargar el grafo: '+e}}
function cerrarGrafo(){document.getElementById('grafo').style.display='none';
 document.getElementById('log').style.display='flex';document.querySelector('.chips').style.display='block';
 document.getElementById('f').style.display='flex';openChat(active)}
function prepararGrafo(){const r=gc.getBoundingClientRect();gc.width=r.width*devicePixelRatio;gc.height=r.height*devicePixelRatio;
 grafoNodes=grafoData.nodes.map((n,i)=>{const a=i*2.399963,rad=40+22*Math.sqrt(i);
  return Object.assign({},n,{x:gc.width/2/devicePixelRatio+rad*Math.cos(a),y:gc.height/2/devicePixelRatio+rad*Math.sin(a),vx:0,vy:0})});
 const by={};grafoNodes.forEach(n=>by[n.id]=n);grafoData._by=by;
 for(let it=0;it<140;it++){ // layout de fuerzas simple, determinista
  for(const a of grafoNodes){a.vx*=0.82;a.vy*=0.82;
   for(const b of grafoNodes){if(a===b)continue;let dx=a.x-b.x,dy=a.y-b.y,d2=dx*dx+dy*dy+40;
    a.vx+=dx/d2*260;a.vy+=dy/d2*260}
   a.vx+=(gc.width/2/devicePixelRatio-a.x)*0.002;a.vy+=(gc.height/2/devicePixelRatio-a.y)*0.002}
  for(const e of grafoData.edges){const a=by[e.from],b=by[e.to];if(!a||!b)continue;
   let dx=b.x-a.x,dy=b.y-a.y,d=Math.hypot(dx,dy)||1,f=(d-110)*0.012;
   a.vx+=dx/d*f;a.vy+=dy/d*f;b.vx-=dx/d*f;b.vy-=dy/d*f}
  for(const a of grafoNodes){a.x+=a.vx;a.y+=a.vy}}
 const st=grafoData.stats;
 document.getElementById('grafoInfo').textContent=st.notes+' notas · '+st.tags+' etiquetas · '+st.missing+' enlaces faltantes · '+st.edges+' conexiones · '+st.orphans+' huérfanas · '+st.components+' componentes'+(st.hubs&&st.hubs.length?'\nCentros (hubs): '+st.hubs.join(', '):'');
 dibujarGrafo()}
function visibleGrafo(n){const q=document.getElementById('grafoBuscar').value.toLowerCase(),f=document.getElementById('grafoFiltro').value;
 if(f==='huerfana'&&!n.orphan)return false; if(f&&f!=='huerfana'&&n.kind!==f)return false;
 return !q||(n.label+' '+(n.path||'')).toLowerCase().includes(q)}
function dibujarGrafo(){if(!grafoData)return;const W=gc.width/devicePixelRatio,H=gc.height/devicePixelRatio;
 gx.setTransform(devicePixelRatio,0,0,devicePixelRatio,0,0);gx.clearRect(0,0,W,H);
 gx.translate(grafoOX,grafoOY);gx.scale(grafoScale,grafoScale);
 const by=grafoData._by;
 gx.strokeStyle='rgba(126,224,143,.35)';gx.lineWidth=1/grafoScale;
 for(const e of grafoData.edges){const a=by[e.from],b=by[e.to];
  if(!a||!b||!visibleGrafo(a)||!visibleGrafo(b))continue;
  gx.beginPath();gx.moveTo(a.x,a.y);gx.lineTo(b.x,b.y);gx.stroke()}
 for(const n of grafoNodes){if(!visibleGrafo(n))continue;
  const r=5+Math.min(14,n.degree*1.6);
  gx.fillStyle=n===grafoSel?'#ffd54f':n.kind==='etiqueta'?'#64b5f6':n.kind==='faltante'?'#e57373':n.orphan?'#9e9e9e':'#57b96e';
  gx.beginPath();gx.arc(n.x,n.y,r,0,7);gx.fill();
  gx.fillStyle='#eef3ee';gx.font=(12/grafoScale+3)+'px system-ui';gx.fillText(n.label.slice(0,34),n.x+r+3,n.y+4)}}
function nodoEn(ev){const r=gc.getBoundingClientRect();
 const x=(ev.clientX-r.left-grafoOX)/grafoScale,y=(ev.clientY-r.top-grafoOY)/grafoScale;
 let best=null,bd=1e9;for(const n of grafoNodes){if(!visibleGrafo(n))continue;
  const d=Math.hypot(n.x-x,n.y-y);if(d<bd){bd=d;best=n}}return bd<26?best:null}
gc.onpointerdown=ev=>{gc.setPointerCapture(ev.pointerId);const n=nodoEn(ev);
 if(n){grafoDrag=n;grafoSel=n;infoNodo(n)}else grafoPan={x:ev.clientX-grafoOX,y:ev.clientY-grafoOY};dibujarGrafo()};
gc.onpointermove=ev=>{const r=gc.getBoundingClientRect();
 if(grafoDrag){grafoDrag.x=(ev.clientX-r.left-grafoOX)/grafoScale;grafoDrag.y=(ev.clientY-r.top-grafoOY)/grafoScale;dibujarGrafo()}
 else if(grafoPan){grafoOX=ev.clientX-grafoPan.x;grafoOY=ev.clientY-grafoPan.y;dibujarGrafo()}};
gc.onpointerup=()=>{grafoDrag=null;grafoPan=null};
gc.onwheel=ev=>{ev.preventDefault();grafoScale=Math.max(.25,Math.min(4,grafoScale*(ev.deltaY<0?1.12:.89)));dibujarGrafo()};
function infoNodo(n){const vec=new Set();
 grafoData.edges.forEach(e=>{if(e.from===n.id)vec.add(grafoData._by[e.to].label);
  if(e.to===n.id)vec.add(grafoData._by[e.from].label)});
 document.getElementById('grafoInfo').textContent=n.label+' ('+n.kind+')'+(n.path?'\n'+n.path:'')+
  '\n'+n.degree+' conexiones'+(vec.size?'\nVecinos: '+[...vec].join(', '):'\nHuérfana: sin conexiones todavía.')}
document.getElementById('grafoBtn').onclick=abrirGrafo;
document.getElementById('grafoVolver').onclick=cerrarGrafo;
document.getElementById('grafoBuscar').oninput=dibujarGrafo;
document.getElementById('grafoFiltro').onchange=dibujarGrafo;
loadList().then(()=>openChat(active));
setInterval(()=>{if(!document.getElementById('buscar').value)loadList()},15000);
</script></body></html>`
