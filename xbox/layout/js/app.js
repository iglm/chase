"use strict";
/* Chase Xbox: app UWP para televisor y control.
   El cerebro es Chase en el servidor del dueno (API /v1, modelo "chase");
   esta app es la pantalla nativa en la consola, en Modo Desarrollador. */

// Apaga el modo mouse: la cruceta genera flechas de teclado.
try { navigator.gamepadInputEmulation = "keyboard"; } catch (e) { /* navegador */ }
try {
  var view = Windows.UI.ViewManagement.ApplicationView.getForCurrentView();
  view.setDesiredBoundsMode(Windows.UI.ViewManagement.ApplicationViewBoundsMode.useCoreWindow);
} catch (e) { /* fuera de UWP */ }

var $ = function (id) { return document.getElementById(id); };
var history = []; // {role, content} para continuidad de la conversacion

function addMsg(text, who) {
  var div = document.createElement("div");
  div.className = "msg " + who;
  div.textContent = text;
  $("messages").appendChild(div);
  $("chat").scrollTop = $("chat").scrollHeight;
  return div;
}
function setStatus(text, ok) {
  var s = $("status");
  s.textContent = text;
  s.className = "status" + (ok ? " ok" : "");
}
function server() { return $("server").value.replace(/\/+$/, ""); }
function headers() {
  var h = { "Content-Type": "application/json" };
  var t = $("token").value.trim();
  if (t) h["Authorization"] = "Bearer " + t;
  return h;
}

function isSecureOrLocal(url) {
  var u = String(url || "").toLowerCase();
  return u.indexOf("https://") === 0 ||
    /^http:\/\/(127\.0\.0\.1|localhost|\[::1\]|10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(u);
}

function fetchWithTimeout(url, opts, ms) {
  if (typeof AbortController === "undefined") return fetch(url, opts);
  var ctrl = new AbortController();
  var t = setTimeout(function () { ctrl.abort(); }, ms);
  var cfg = Object.assign({}, opts || {}, { signal: ctrl.signal });
  return fetch(url, cfg).then(function (r) { clearTimeout(t); return r; },
    function (e) { clearTimeout(t); throw e; });
}

function probe() {
  var base = server();
  if ($("token").value.trim() && !isSecureOrLocal(base)) {
    setStatus("Advertencia: usa HTTPS para no enviar el token sin cifrar.", false);
    return Promise.resolve();
  }
  setStatus("Probando conexión…", false);
  return fetchWithTimeout(base + "/models", { headers: headers() }, 15000)
    .then(function (r) {
      if (!r.ok) throw new Error("HTTP " + r.status);
      return r.json();
    })
    .then(function () { setStatus("Conectado a tu Chase", true); })
    .catch(function (e) {
      setStatus("Sin conexión (" + e.message + "): revisa servidor y token", false);
    });
}

function send(text) {
  text = (text || "").trim();
  if (!text) return;
  var base = server();
  if ($("token").value.trim() && !isSecureOrLocal(base)) {
    setStatus("Advertencia: usa HTTPS para no enviar el token sin cifrar.", false);
    return;
  }
  addMsg(text, "user");
  history.push({ role: "user", content: text });
  var pending = addMsg("Chase está pensando…", "chase");
  fetchWithTimeout(base + "/chat/completions", {
    method: "POST",
    headers: headers(),
    body: JSON.stringify({ model: "chase", messages: history.slice(-20) })
  }, 60000)
    .then(function (r) {
      if (!r.ok) throw new Error("HTTP " + r.status);
      return r.json();
    })
    .then(function (data) {
      var reply = (data.choices && data.choices[0] &&
        data.choices[0].message && data.choices[0].message.content) ||
        "(respuesta vacía)";
      pending.textContent = reply;
      history.push({ role: "assistant", content: reply });
      $("chat").scrollTop = $("chat").scrollHeight;
    })
    .catch(function (e) {
      pending.textContent = "No pude hablar con tu servidor Chase (" + e.message +
        "). Revisa la conexión a internet de la consola y el token en Ajustes.";
    });
}

/* Navegacion espacial con cruceta/flechas: foco al vecino mas cercano. */
function focusables() {
  return Array.prototype.slice.call(
    document.querySelectorAll("button, input"));
}
document.addEventListener("keydown", function (ev) {
  var key = ev.key;
  if (key === "Enter" && document.activeElement === $("input")) {
    send($("input").value); $("input").value = ""; return;
  }
  if (key === "Escape" || key === "BrowserBack") { // B
    $("input").focus(); return;
  }
  if (key === "y" || key === "Y") { // Y: ir a escribir
    if (document.activeElement.tagName !== "INPUT") { $("input").focus(); ev.preventDefault(); }
    return;
  }
  var dir = { ArrowUp: [0, -1], ArrowDown: [0, 1], ArrowLeft: [-1, 0], ArrowRight: [1, 0] }[key];
  if (!dir) return;
  if (document.activeElement.tagName === "INPUT" &&
      (key === "ArrowLeft" || key === "ArrowRight")) return; // cursor en el texto
  ev.preventDefault();
  var cur = document.activeElement.getBoundingClientRect();
  var cx = cur.left + cur.width / 2, cy = cur.top + cur.height / 2;
  var best = null, bestScore = Infinity;
  focusables().forEach(function (el) {
    if (el === document.activeElement) return;
    var r = el.getBoundingClientRect();
    var dx = (r.left + r.width / 2) - cx, dy = (r.top + r.height / 2) - cy;
    if (dx * dir[0] + dy * dir[1] <= 0) return;
    var score = Math.abs(dx * dir[1]) + Math.abs(dy * dir[0]) +
      (Math.abs(dx * dir[0]) + Math.abs(dy * dir[1])) * 0.2;
    if (score < bestScore) { bestScore = score; best = el; }
  });
  if (best) best.focus();
});

$("send").addEventListener("click", function () {
  send($("input").value); $("input").value = "";
});
Array.prototype.forEach.call(document.querySelectorAll(".quick"), function (b) {
  b.addEventListener("click", function () { send(b.getAttribute("data-prompt")); });
});
$("save").addEventListener("click", function () {
  try {
    localStorage.setItem("chase-server", $("server").value);
    localStorage.setItem("chase-token", $("token").value);
  } catch (e) { /* sin almacenamiento */ }
  probe();
});

/* Arranque */
try {
  var savedServer = localStorage.getItem("chase-server");
  var savedToken = localStorage.getItem("chase-token");
  if (savedServer) $("server").value = savedServer;
  if (savedToken) $("token").value = savedToken;
} catch (e) { /* primera vez */ }

addMsg("Hola, Lucas. Soy Chase en tu Xbox. Escríbeme con el control o usa un atajo; " +
  "si es la primera vez, pega en Ajustes el token que te da /api en Telegram y pulsa Guardar.", "system");
probe();
$("input").focus();
