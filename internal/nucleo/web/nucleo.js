// Tanda 2 tramo núcleo — espejo JS de los núcleos Go (D11/D55, D83, D96, D17, D34).
export function crearParserSSE(alEvento) {
  let resto = "";
  return {
    alimentar(trozo) {
      resto += trozo;
      let i;
      while ((i = resto.indexOf("\n\n")) >= 0) {
        const bloque = resto.slice(0, i); resto = resto.slice(i + 2);
        for (const linea of bloque.split("\n")) {
          if (linea.startsWith("data: ")) alEvento(JSON.parse(linea.slice(6)));
        }
      }
    },
    pendiente: () => resto,
  };
}

// Streaming token a token con Detener (AbortController) y medición primer texto.
export async function chatStreaming(url, cuerpo, { alToken, senal, ahora = () => performance.now(), fetchFn = fetch } = {}) {
  const inicio = ahora(); let primerTexto = null, tokens = 0, fin = null;
  const resp = await fetchFn(url, { method: "POST", body: JSON.stringify(cuerpo),
    headers: { "Content-Type": "application/json" }, signal: senal });
  if (!resp.ok || !resp.body) throw new Error("chat streaming: HTTP " + resp.status);
  const lector = resp.body.getReader(); const dec = new TextDecoder();
  const parser = crearParserSSE((ev) => {
    if (ev.tipo === "token") {
      if (primerTexto === null) primerTexto = ahora() - inicio;
      tokens++; alToken?.(ev.texto);
    } else fin = ev;
  });
  for (;;) { const { done, value } = await lector.read(); if (done) break;
    parser.alimentar(dec.decode(value, { stream: true })); }
  return { tokens, primerTextoMs: primerTexto, cumplePrimerTexto: primerTexto !== null && primerTexto < 2000, fin };
}

export function elegirModo(ramGB, forzado = "") {
  if (forzado === "ligero" || (forzado === "" && ramGB > 0 && ramGB <= 4))
    return { nombre: "ligero", maxContextoTok: 8000, concurrencia: 1, animaciones: false, miniaturas: false };
  return { nombre: "normal", maxContextoTok: 64000, concurrencia: 4, animaciones: true, miniaturas: true };
}

export function aplicarA11y(doc, { reducirMovimiento = false, escalaLetra = 1, contrasteAlto = false } = {}) {
  if (escalaLetra < 1 || escalaLetra > 2) throw new Error("escala de letra fuera de 1.0–2.0");
  doc.documentElement.style.fontSize = `${escalaLetra * 100}%`;
  doc.documentElement.classList.toggle("reducir-movimiento", !!reducirMovimiento);
  doc.documentElement.classList.toggle("contraste-alto", !!contrasteAlto);
  return { reducirMovimiento, escalaLetra, contrasteAlto };
}

export const escaparHTML = (s) => String(s).replace(/[&<>"']/g,
  (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

export function diffHTML(lineas) {
  const signo = { igual: " ", quita: "-", agrega: "+" };
  return lineas.map((l) => `<div class="diff-${l.tipo}">${signo[l.tipo] ?? "?"} ${escaparHTML(l.texto)}</div>`).join("");
}

export function iframeMiniApp(nombre) {
  return `<iframe title="${escaparHTML(nombre)}" sandbox="allow-scripts" referrerpolicy="no-referrer" loading="lazy"></iframe>`;
}
export const miniAppFertilizante = (kgPorHa, ha) => {
  if (kgPorHa < 0 || ha <= 0) throw new Error("dosis o área inválida");
  return kgPorHa * ha;
};
