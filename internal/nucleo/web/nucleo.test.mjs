import { test } from "node:test";
import assert from "node:assert/strict";
import { crearParserSSE, chatStreaming, elegirModo, aplicarA11y, diffHTML, iframeMiniApp, miniAppFertilizante } from "./nucleo.js";

test("D11/D55 parser SSE incremental por trozos", () => {
  const evs = []; const p = crearParserSSE((e) => evs.push(e));
  p.alimentar('data: {"tipo":"token","texto":"Ho');
  p.alimentar('la"}\n\ndata: {"tipo":"fin","tokens":1}\n\n');
  assert.deepEqual(evs.map((e) => e.tipo), ["token", "fin"]);
  assert.equal(evs[0].texto, "Hola");
});

test("D55 chatStreaming mide primer texto y cuenta tokens", async () => {
  let t = 0; const trozos = ['data: {"tipo":"token","texto":"a"}\n\n',
    'data: {"tipo":"token","texto":"b"}\n\ndata: {"tipo":"fin","tokens":2}\n\n'];
  const fetchFn = async () => ({ ok: true, status: 200, body: { getReader: () => ({
    read: async () => trozos.length
      ? { done: false, value: new TextEncoder().encode(trozos.shift()) }
      : { done: true } }) } });
  const vistos = [];
  const r = await chatStreaming("/api/chat", {}, { alToken: (x) => vistos.push(x),
    ahora: () => (t += 100), fetchFn });
  assert.deepEqual(vistos, ["a", "b"]); assert.equal(r.tokens, 2);
  assert.ok(r.primerTextoMs > 0 && r.cumplePrimerTexto);
});

test("D83 modo ligero en 4GB", () => {
  assert.equal(elegirModo(4).nombre, "ligero");
  assert.equal(elegirModo(16).nombre, "normal");
  assert.equal(elegirModo(16, "ligero").animaciones, false);
});

test("D96 a11y letra grande y reduced-motion", () => {
  const clases = new Set();
  const doc = { documentElement: { style: {}, classList: {
    toggle: (c, on) => on ? clases.add(c) : clases.delete(c) } } };
  aplicarA11y(doc, { reducirMovimiento: true, escalaLetra: 1.5 });
  assert.equal(doc.documentElement.style.fontSize, "150%");
  assert.ok(clases.has("reducir-movimiento"));
  assert.throws(() => aplicarA11y(doc, { escalaLetra: 3 }));
});

test("D17/D34 mini-app sandbox, cálculo y diff escapado", () => {
  assert.match(iframeMiniApp("Fert"), /sandbox="allow-scripts"/);
  assert.doesNotMatch(iframeMiniApp("Fert"), /allow-same-origin/);
  assert.equal(miniAppFertilizante(200, 2.5), 500);
  assert.doesNotMatch(diffHTML([{ tipo: "quita", texto: "<script>" }]), /<script>/);
});
