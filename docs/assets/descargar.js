/* Chase — página de descarga: detección de equipo + datos vivos de la
 * última release. Sin dependencias. La lógica de detección es pura y se
 * prueba en scripts/descargar.test.mjs (node). */
(function (root) {
  "use strict";

  var BASE = "https://github.com/iglm/chase/releases/latest/download/";
  var API = "https://api.github.com/repos/iglm/chase/releases/latest";

  /* Respaldo horneado: última release verificada al publicar la página.
   * Si hay internet, la API de GitHub lo reemplaza por el dato vivo; si
   * no hay internet, la página lo dice y estos datos quedan como foto
   * fechada, nunca como promesa. */
  var RESPALDO = {
    version: "v0.07",
    fecha: "2026-12-18",
    tamanos: {
      "chase-windows-amd64.zip": 6092259,
      "chase-macos-arm64.tar.gz": 5675007,
      "chase-macos-amd64.tar.gz": 6033460,
      "chase-linux-amd64.tar.gz": 5950030,
      "chase-linux-amd64.deb": 4888006,
      "chase-linux-arm64.tar.gz": 5483216,
      "chase-linux-arm64.deb": 4432762,
      "chase-linux-armv7.tar.gz": 5658123,
      "chase-linux-armv6.tar.gz": 5663725,
      "chase-linux-386.tar.gz": 5645708,
      "chase-linux-riscv64.tar.gz": 5521894,
      "chase-linux-ppc64le.tar.gz": 5435675,
      "chase-linux-s390x.tar.gz": 5842565,
      "chase-termux-android-arm64.tar.gz": 5483216,
      "Chase.apk": 11171344,
      "chase-usb-portable.zip": 29071182,
      "chaseusb.apkovl.tar.gz": 6036088,
      "SHA256SUMS.txt": 1630
    }
  };

  /* Catálogo: clave -> archivo de la release. Android tiene APK
   * publicado y firmado con la llave estable; Termux queda como
   * alternativa. iOS no tiene binario: se ofrece hablarle por
   * Telegram o la API, sin botón falso. */
  var CATALOGO = {
    windows: "chase-windows-amd64.zip",
    macosArm: "chase-macos-arm64.tar.gz",
    macosIntel: "chase-macos-amd64.tar.gz",
    linuxAmd64: "chase-linux-amd64.tar.gz",
    linuxAmd64Deb: "chase-linux-amd64.deb",
    linuxArm64: "chase-linux-arm64.tar.gz",
    linuxArm64Deb: "chase-linux-arm64.deb",
    linuxArmv7: "chase-linux-armv7.tar.gz",
    linuxArmv6: "chase-linux-armv6.tar.gz",
    linux386: "chase-linux-386.tar.gz",
    linuxRiscv: "chase-linux-riscv64.tar.gz",
    linuxPpc: "chase-linux-ppc64le.tar.gz",
    linuxS390: "chase-linux-s390x.tar.gz",
    termux: "chase-termux-android-arm64.tar.gz",
    apk: "Chase.apk",
    usb: "chase-usb-portable.zip",
    usbOs: "chaseusb.apkovl.tar.gz",
    sha: "SHA256SUMS.txt"
  };

  /* Detección pura: entra {ua, plataforma, arquitectura} (userAgentData
   * de alta entropía cuando el navegador lo da) y sale la recomendación.
   * macOS: el UA clásico dice "Intel" incluso en Apple Silicon, así que
   * sin arquitectura confirmada se ofrecen los dos, nunca se adivina. */
  function detectar(e) {
    var ua = (e.ua || "").toLowerCase();
    var plat = (e.plataforma || "").toLowerCase();
    var arch = (e.arquitectura || "").toLowerCase();
    if (/android/.test(ua) || plat === "android")
      return { sistema: "android", principal: "apk", alternativas: ["termux"] };
    if (/iphone|ipad|ipod/.test(ua) || plat === "ios")
      return { sistema: "ios", principal: null, alternativas: [] };
    if (/windows/.test(ua) || plat === "windows")
      return { sistema: "windows", principal: "windows", alternativas: ["usb"] };
    if (/macintosh|mac os x/.test(ua) || plat === "macos") {
      if (arch === "arm") return { sistema: "macos", principal: "macosArm", alternativas: ["macosIntel"] };
      if (arch === "x86") return { sistema: "macos", principal: "macosIntel", alternativas: ["macosArm"] };
      return { sistema: "macos", principal: "macosArm", alternativas: ["macosIntel"], archIncierta: true };
    }
    if (/linux|x11|cros/.test(ua) || plat === "linux" || plat === "chrome os") {
      if (/aarch64|arm64/.test(ua) || arch === "arm")
        return { sistema: "linux", principal: "linuxArm64", alternativas: ["linuxArm64Deb", "linuxAmd64"] };
      if (/armv7/.test(ua)) return { sistema: "linux", principal: "linuxArmv7", alternativas: ["linuxArmv6"] };
      if (/i[3-6]86/.test(ua)) return { sistema: "linux", principal: "linux386", alternativas: ["linuxAmd64"] };
      return { sistema: "linux", principal: "linuxAmd64", alternativas: ["linuxAmd64Deb", "linuxArm64", "usb"] };
    }
    return { sistema: "desconocido", principal: null, alternativas: [] };
  }

  function formatoTamano(bytes, lang) {
    if (!bytes) return "";
    var mb = bytes / 1048576;
    var s = mb >= 10 ? mb.toFixed(0) : mb.toFixed(1);
    if (lang === "es") s = s.replace(".", ",");
    return s + " MB";
  }

  var api = { BASE: BASE, API: API, RESPALDO: RESPALDO, CATALOGO: CATALOGO,
              detectar: detectar, formatoTamano: formatoTamano };
  if (typeof module !== "undefined" && module.exports) { module.exports = api; return; }
  root.ChaseDescarga = api;

  /* ---- Solo navegador ---- */
  var T = root.CHASE_I18N || {};
  var lang = document.documentElement.lang || "es";
  var datos = { version: RESPALDO.version, fecha: RESPALDO.fecha,
                tamanos: RESPALDO.tamanos, vivo: false };

  function $(id) { return document.getElementById(id); }
  function enlace(clave) { return BASE + CATALOGO[clave]; }
  function tam(clave) { return formatoTamano(datos.tamanos[CATALOGO[clave]], lang); }

  function pintarMeta() {
    var f = datos.fecha;
    try { f = new Date(datos.fecha + (datos.fecha.length === 10 ? "T12:00:00" : ""))
      .toLocaleDateString(lang === "es" ? "es-CO" : "en-US",
        { year: "numeric", month: "long", day: "numeric" }); } catch (err) {}
    $("meta-version").textContent = datos.version;
    $("meta-fecha").textContent = f;
    $("meta-fuente").textContent = datos.vivo ? T.datoVivo : T.datoRespaldo;
    document.querySelectorAll("[data-tam]").forEach(function (el) {
      el.textContent = tam(el.getAttribute("data-tam"));
    });
  }

  function pintarRecomendado(rec) {
    var caja = $("recomendado"), titulo = $("rec-titulo"),
        boton = $("rec-boton"), nota = $("rec-nota"), alt = $("rec-alt");
    titulo.textContent = T.recTitulo[rec.sistema] || T.recTitulo.desconocido;
    nota.textContent = "";
    alt.innerHTML = "";
    if (!rec.principal) {
      boton.style.display = "none";
      nota.textContent = rec.sistema === "ios" ? T.iosNota : T.desconocidoNota;
      caja.style.display = "";
      return;
    }
    boton.style.display = "";
    boton.href = enlace(rec.principal);
    boton.textContent = "⬇ " + T.descargarPara[rec.sistema] +
      (tam(rec.principal) ? " · " + tam(rec.principal) : "");
    if (rec.sistema === "android") nota.textContent = T.androidNota;
    if (rec.archIncierta) nota.textContent = T.macArchNota;
    if (rec.sistema === "windows") nota.textContent = T.windowsNota;
    if (rec.sistema === "macos" && !rec.archIncierta) nota.textContent = T.macosNota;
    rec.alternativas.forEach(function (clave) {
      var a = document.createElement("a");
      a.href = enlace(clave);
      a.textContent = CATALOGO[clave] + (tam(clave) ? " (" + tam(clave) + ")" : "");
      alt.appendChild(a);
    });
    if (rec.alternativas.length) {
      var p = document.createElement("span");
      p.textContent = T.otrasOpciones + " ";
      alt.insertBefore(p, alt.firstChild);
    }
    caja.style.display = "";
  }

  function sinInternet() {
    var aviso = $("sin-internet");
    if (aviso) aviso.style.display = "";
  }

  function arrancar(rec) {
    pintarMeta();
    pintarRecomendado(rec);
    if (!navigator.onLine) { sinInternet(); return; }
    fetch(API, { headers: { Accept: "application/vnd.github+json" } })
      .then(function (r) { if (!r.ok) throw new Error(r.status); return r.json(); })
      .then(function (rel) {
        datos.version = rel.tag_name;
        datos.fecha = rel.published_at;
        datos.tamanos = {};
        (rel.assets || []).forEach(function (a) { datos.tamanos[a.name] = a.size; });
        datos.vivo = true;
        pintarMeta();
        pintarRecomendado(rec);
      })
      .catch(sinInternet);
  }

  document.addEventListener("DOMContentLoaded", function () {
    var base = { ua: navigator.userAgent, plataforma: "", arquitectura: "" };
    var uad = navigator.userAgentData;
    if (uad && uad.getHighEntropyValues) {
      uad.getHighEntropyValues(["platform", "architecture"])
        .then(function (v) {
          base.plataforma = v.platform || "";
          base.arquitectura = v.architecture || "";
          arrancar(detectar(base));
        })
        .catch(function () { arrancar(detectar(base)); });
    } else {
      arrancar(detectar(base));
    }
  });
})(typeof window !== "undefined" ? window : this);
