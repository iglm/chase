package desktop

// page is the embedded desktop UI: sidebar (Buscar, Chat principal,
// Canales solo visualización, Chats paralelos) + active chat.
// Parallel chats work in parallel for real: sending never blocks
// switching; each chat keeps its own pending state and a dot marks
// replies that arrived while you were in another chat.
const page = `<!doctype html><html lang="es"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Chase Desktop</title><style>
*{box-sizing:border-box}body{font-family:system-ui,Segoe UI,Arial,sans-serif;margin:0;background:#101613;color:#eef3ee}
#app{display:flex;min-height:100vh}
aside{width:300px;flex:0 0 300px;background:#141c17;border-right:1px solid #26352b;padding:16px 12px;display:flex;flex-direction:column;gap:14px}
aside h1{font-size:20px;margin:2px 6px}aside .sub{color:#9fb3a4;font-size:12px;margin:0 6px}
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
@media(max-width:760px){aside{width:210px;flex-basis:210px}.msg{max-width:96%}}
</style></head><body><div id="app">
<aside>
<h1>🐶 Chase Desktop</h1><p class="sub">Local en tu computador. Lo frecuente cuesta 0 tokens.</p>
<input id="buscar" type="search" placeholder="Buscar" aria-label="Buscar chats">
<div><h2>Chat principal</h2><div id="principal"></div></div>
<div><h2>Canales</h2><div id="canales"></div></div>
<div><h2>Chats paralelos</h2><div id="paralelos"></div>
<button id="nuevo">+ Nuevo chat paralelo</button></div>
</aside>
<main>
<div id="titulo">Chat principal</div>
<div id="estado">Habla normal, sin comandos. Puedes cambiar de chat mientras otro responde: trabajan en paralelo.</div>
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
loadList().then(()=>openChat(active));
setInterval(()=>{if(!document.getElementById('buscar').value)loadList()},15000);
</script></body></html>`
